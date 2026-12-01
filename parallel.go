package main

import (
	"math/rand"
	"runtime"
	"sync"
)

type cell struct {
	x, y int
}

type parallelTask struct {
	start, end int
	work       func(int, int)
	done       *sync.WaitGroup
}

type parallelWorkerPool struct {
	jobs  chan parallelTask
	count int
}

var parallelWorkersOnce sync.Once
var parallelWorkers *parallelWorkerPool

func getParallelWorkers() *parallelWorkerPool {
	parallelWorkersOnce.Do(func() {
		count := runtime.GOMAXPROCS(0)
		if count < 1 {
			count = 1
		}

		pool := &parallelWorkerPool{
			jobs:  make(chan parallelTask, count*2),
			count: count,
		}

		for i := 0; i < count; i++ {
			go func() {
				for task := range pool.jobs {
					task.work(task.start, task.end)
					task.done.Done()
				}
			}()
		}

		parallelWorkers = pool
	})

	return parallelWorkers
}

func parallelFor(count int, work func(start, end int)) {
	if count == 0 {
		return
	}

	pool := getParallelWorkers()
	workers := pool.count

	if workers > count {
		workers = count
	}

	chunk := (count + workers - 1) / workers

	var done sync.WaitGroup

	for start := 0; start < count; start += chunk {
		end := start + chunk
		if end > count {
			end = count
		}

		done.Add(1)

		pool.jobs <- parallelTask{
			start: start,
			end:   end,
			work:  work,
			done:  &done,
		}
	}

	done.Wait()
}

type workerRandom struct {
	state uint64
}

func (r *workerRandom) Float64() float64 {
	r.state += 0x9e3779b97f4a7c15

	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z ^= z >> 31

	return float64(z>>11) * (1.0 / (1 << 53))
}

type parallelBuffers struct {
	oldStates     []string
	occupied      []int
	reserved      []bool
	directions    []cell
	proposed      []cell
	canMove       []bool
	newInfections []bool
}

var parallelBufferPool = sync.Pool{
	New: func() any {
		return &parallelBuffers{}
	},
}

func (b *parallelBuffers) resize(count int) {
	if cap(b.oldStates) < count {
		b.oldStates = make([]string, count)
	}
	if cap(b.directions) < count {
		b.directions = make([]cell, count)
	}
	if cap(b.proposed) < count {
		b.proposed = make([]cell, count)
	}
	if cap(b.canMove) < count {
		b.canMove = make([]bool, count)
	}
	if cap(b.newInfections) < count {
		b.newInfections = make([]bool, count)
	}

	b.oldStates = b.oldStates[:count]
	b.directions = b.directions[:count]
	b.proposed = b.proposed[:count]
	b.canMove = b.canMove[:count]
	b.newInfections = b.newInfections[:count]

	gridSize := GridWidth * GridHeight

	if cap(b.occupied) < gridSize {
		b.occupied = make([]int, gridSize)
	}
	if cap(b.reserved) < gridSize {
		b.reserved = make([]bool, gridSize)
	}

	b.occupied = b.occupied[:gridSize]
	b.reserved = b.reserved[:gridSize]

	clear(b.occupied)
	clear(b.reserved)
	clear(b.canMove)
	clear(b.newInfections)
}

// updateAgentsParallel is the IMPROVED parallel step.
//
// It follows the same rules as Adam's original version, but moves the slow
// one-core work into the parallel phases:
//   - Picking directions: each chunk now uses its own workerRandom inside
//     Phase 1, instead of one thread using the shared rng for everyone.
//   - The snapshot and grid fill (Phase 0) run in parallel.
//   - The grid is updated during Phase 2 for the people who move, instead of
//     being wiped and rebuilt for everyone in a separate one-core phase.
//
// Only Phase 2 (resolving moves) is left on one core, so far less of each step
// is serial and the speed-up can grow with more cores.
func updateAgentsParallel(agents []Agent, rng *rand.Rand) {
	count := len(agents)
	if count == 0 {
		return
	}

	buffers := parallelBufferPool.Get().(*parallelBuffers)
	buffers.resize(count)
	defer parallelBufferPool.Put(buffers)

	oldStates := buffers.oldStates
	occupied := buffers.occupied

	// One seed per phase, taken from the shared rng on this thread only.
	// Each chunk then makes its own random numbers from it (workerRandom),
	// so the workers never share a random number generator.
	moveSeed := uint64(rng.Int63())
	infectionSeed := uint64(rng.Int63())
	stateSeed := uint64(rng.Int63())

	// Phase 0 (parallel): remember everyone's state and fill the grid.
	// Each person writes only their own oldStates entry and their own cell,
	// and no two people share a cell, so no two workers write the same place.
	parallelFor(count, func(start, end int) {
		for i := start; i < end; i++ {
			a := &agents[i]
			oldStates[i] = a.State
			occupied[a.Y*GridWidth+a.X] = i + 1
		}
	})

	// Phase 1 (parallel): pick a direction, propose a move, and progress recovery.
	// A move is only proposed into a cell that was empty at the START of the step.
	parallelFor(count, func(start, end int) {
		local := workerRandom{
			state: moveSeed ^
				uint64(start+1)*0x9e3779b97f4a7c15,
		}

		for i := start; i < end; i++ {
			a := &agents[i]

			buffers.proposed[i] = cell{a.X, a.Y}

			if !a.Quarantined {
				dx := int(local.Float64()*3) - 1 // -1, 0 or +1
				dy := int(local.Float64()*3) - 1
				nx := a.X + dx
				ny := a.Y + dy

				if nx >= 0 && nx < GridWidth &&
					ny >= 0 && ny < GridHeight &&
					occupied[ny*GridWidth+nx] == 0 &&
					isLand(nx, ny) {

					buffers.proposed[i] = cell{nx, ny}
					buffers.canMove[i] = true
				}
			}

			if oldStates[i] == Infected ||
				oldStates[i] == Asymptomatic {

				a.InfectedCounter--

				if a.InfectedCounter <= 0 {
					a.State = Recovered
					a.Quarantined = false
				}
			}
		}
	})

	// Phase 2 (one core): resolve moves in person-number order, so the lower
	// number wins a clash. The grid is updated here for movers only (free the
	// old cell, take the new one), so it is correct afterwards without a rebuild.
	for i := range agents {
		if !buffers.canMove[i] {
			continue
		}

		target := buffers.proposed[i]
		pos := target.y*GridWidth + target.x

		if buffers.reserved[pos] {
			continue
		}

		buffers.reserved[pos] = true

		occupied[agents[i].Y*GridWidth+agents[i].X] = 0
		occupied[pos] = i + 1

		agents[i].X = target.x
		agents[i].Y = target.y
	}

	// Phase 3 (parallel): find infections. Same as the original.
	parallelFor(count, func(start, end int) {
		local := workerRandom{
			state: infectionSeed ^
				uint64(start+1)*0x9e3779b97f4a7c15,
		}

		for i := start; i < end; i++ {
			if oldStates[i] != Normal {
				continue
			}

			a := &agents[i]

			var neighbours [9]int
			neighbourCount := 0

			for dy := -1; dy <= 1; dy++ {
				y := a.Y + dy

				if y < 0 || y >= GridHeight {
					continue
				}

				for dx := -1; dx <= 1; dx++ {
					x := a.X + dx

					if x < 0 || x >= GridWidth {
						continue
					}

					j := occupied[y*GridWidth+x] - 1

					if j < 0 ||
						(oldStates[j] != Infected &&
							oldStates[j] != Asymptomatic) {
						continue
					}

					at := neighbourCount

					for at > 0 && neighbours[at-1] > j {
						neighbours[at] = neighbours[at-1]
						at--
					}

					neighbours[at] = j
					neighbourCount++
				}
			}

			for k := 0; k < neighbourCount; k++ {
				j := neighbours[k]

				chance := InfectionChance

				if a.Vaccinated {
					chance *= 1 - VaccineRiskReduction
				}

				if oldStates[j] == Asymptomatic {
					chance *= 0.65
				}

				if local.Float64() < chance {
					buffers.newInfections[i] = true
					break
				}
			}
		}
	})

	// Phase 4 (parallel): apply infections. Same as the original.
	parallelFor(count, func(start, end int) {
		local := workerRandom{
			state: stateSeed ^
				uint64(start+1)*0xbf58476d1ce4e5b9,
		}

		for i := start; i < end; i++ {
			if !buffers.newInfections[i] ||
				agents[i].State != Normal {
				continue
			}

			a := &agents[i]

			if local.Float64() < AsymptomaticRate {
				a.State = Asymptomatic
			} else {
				a.State = Infected
			}

			a.InfectedCounter = RecoverySteps

			quarantineChance := 0.70

			if a.State == Asymptomatic {
				quarantineChance = 0.15
			}

			a.Quarantined =
				local.Float64() < quarantineChance
		}
	})
}
