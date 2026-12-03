package main

import (
	"math/rand"
	"reflect"
	"runtime"
	"testing"
)

func threeLandCells(t *testing.T) (int, int) {
	t.Helper()
	for y := 0; y < GridHeight; y++ {
		for x := 0; x+2 < GridWidth; x++ {
			if isLand(x, y) && isLand(x+1, y) && isLand(x+2, y) {
				return x, y
			}
		}
	}
	t.Fatal("no three adjacent land cells")
	return 0, 0
}

func setupMovement(t *testing.T) ([]Agent, int, int) {
	t.Helper()
	clear(occupied)
	t.Cleanup(func() { clear(occupied) })
	x, y := threeLandCells(t)
	people := []Agent{
		{X: x, Y: y, State: Normal},
		{X: x + 1, Y: y, State: Normal},
	}
	occupied[y*GridWidth+x] = 1
	occupied[y*GridWidth+x+1] = 2
	return people, x, y
}

func TestUniqueAgentPositions(t *testing.T) {
	clear(occupied)
	t.Cleanup(func() { clear(occupied) })
	x, y := threeLandCells(t)
	people := make([]Agent, 3)

	placeAgents(people, []Point{
		{float64(x), float64(y)},
		{float64(x + 1), float64(y)},
		{float64(x + 2), float64(y)},
	}, rand.New(rand.NewSource(42)))

	assertPopulation(t, people, 3)
	assertOccupancy(t, people)
}

func TestIsOccupied(t *testing.T) {
	_, x, y := setupMovement(t)
	if !isOccupied(x, y) || !isOccupied(x+1, y) || isOccupied(x+2, y) {
		t.Fatal("occupancy lookup does not match the grid")
	}
}

func TestAgentStaysWhenCellOccupied(t *testing.T) {
	people, x, y := setupMovement(t)
	tryMoveAgent(people, 0, 1, 0)

	if people[0].X != x || people[0].Y != y {
		t.Fatal("agent moved into occupied cell")
	}
}

func TestAgentMovesToEmptyCell(t *testing.T) {
	people, x, y := setupMovement(t)
	tryMoveAgent(people, 1, 1, 0)

	if people[1].X != x+2 || people[1].Y != y ||
		isOccupied(x+1, y) || !isOccupied(x+2, y) {
		t.Fatal("move or occupancy update incorrect")
	}
}

func TestMoveAgentAvoidsOccupiedCells(t *testing.T) {
	people, _, _ := setupMovement(t)
	r := rand.New(rand.NewSource(42))

	for i := 0; i < 100; i++ {
		moveAgent(people, 0, r)
		assertPopulation(t, people, 2)
		assertOccupancy(t, people)
	}
}

// Validates population integrity in both serial and parallel simulations.
func assertPopulation(t *testing.T, people []Agent, expected int) {
	t.Helper()

	if len(people) != expected {
		t.Fatalf("got %d agents, want %d", len(people), expected)
	}

	seen := make(map[int]bool, len(people))

	for _, a := range people {
		if a.X < 0 || a.X >= GridWidth ||
			a.Y < 0 || a.Y >= GridHeight ||
			!isLand(a.X, a.Y) {
			t.Fatalf("agent outside land: (%d,%d)", a.X, a.Y)
		}

		pos := a.Y*GridWidth + a.X

		if seen[pos] {
			t.Fatalf("duplicate position (%d,%d)", a.X, a.Y)
		}

		seen[pos] = true

		switch a.State {
		case Normal, Infected, Asymptomatic, Recovered:
		default:
			t.Fatalf("invalid state %q", a.State)
		}
	}

	_, f := makeFrame(people, 0)

	if f.Normal+f.Infected+f.Asymptomatic+f.Recovered != expected {
		t.Fatal("health-state counts do not equal population")
	}
}

// Validates the global occupancy grid used by the serial implementation.
// The parallel implementation maintains its own local occupancy buffer.
func assertOccupancy(t *testing.T, people []Agent) {
	t.Helper()

	seen := make(map[int]bool, len(people))

	for i, a := range people {
		pos := a.Y*GridWidth + a.X
		seen[pos] = true

		if occupied[pos] != i+1 {
			t.Fatalf(
				"incorrect occupancy entry for agent %d at (%d,%d)",
				i, a.X, a.Y,
			)
		}
	}

	// Check that empty cells do not contain stale occupancy entries.
	for pos, entry := range occupied {
		if entry != 0 && !seen[pos] {
			t.Fatalf("stale occupancy entry at grid position %d", pos)
		}
	}
}

func deterministicRun(t *testing.T, parallel bool) []Agent {
	t.Helper()
	clear(occupied)

	land := make([]Point, 0)

	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			if isLand(x, y) {
				land = append(land, Point{
					float64(x),
					float64(y),
				})
			}
		}
	}

	people := make([]Agent, 100000)
	r := rand.New(rand.NewSource(42))
	placeAgents(people, land, r)

	for i := 0; i < InitialInfected; i++ {
		people[i].State = Infected
		people[i].InfectedCounter = RecoverySteps
	}

	assertPopulation(t, people, 100000)
	assertOccupancy(t, people)

	for s := 0; s < 3; s++ {
		if parallel {
			updateAgentsParallel(people, r)
		} else {
			updateAgents(people, r)
		}

		assertPopulation(t, people, 100000)

		// Only the serial implementation maintains the global grid.
		if !parallel {
			assertOccupancy(t, people)
		}
	}

	return people
}

func TestSimulationRepeatableAndValid(t *testing.T) {
	previous := runtime.GOMAXPROCS(2)
	defer runtime.GOMAXPROCS(previous)

	for _, mode := range []struct {
		name     string
		parallel bool
	}{
		{"serial", false},
		{"parallel", true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			first := deterministicRun(t, mode.parallel)
			second := deterministicRun(t, mode.parallel)

			if !reflect.DeepEqual(first, second) {
				t.Fatal("same seed and configuration produced different results")
			}
		})
	}

	clear(occupied)
}

// Verifies that a quarantined agent remains stationary,
// recovers at the correct time and is released from quarantine.
func TestQuarantinedAgentRecovery(t *testing.T) {
	for _, mode := range []struct {
		name   string
		update func([]Agent, *rand.Rand)
		state  string
	}{
		{"serial/infected", updateAgents, Infected},
		{"parallel/infected", updateAgentsParallel, Infected},
		{"serial/asymptomatic", updateAgents, Asymptomatic},
		{"parallel/asymptomatic", updateAgentsParallel, Asymptomatic},
	} {
		t.Run(mode.name, func(t *testing.T) {
			clear(occupied)
			t.Cleanup(func() { clear(occupied) })

			x, y := threeLandCells(t)

			people := []Agent{
				{
					X:               x,
					Y:               y,
					State:           mode.state,
					Quarantined:     true,
					InfectedCounter: 2,
				},
			}

			occupied[y*GridWidth+x] = 1
			r := rand.New(rand.NewSource(42))

			// First step: remain quarantined and progress recovery.
			mode.update(people, r)

			if people[0].X != x || people[0].Y != y {
				t.Fatal("quarantined agent moved")
			}

			if people[0].InfectedCounter != 1 {
				t.Fatal("recovery counter did not decrease correctly")
			}

			if people[0].State != mode.state || !people[0].Quarantined {
				t.Fatal("agent recovered or left quarantine too early")
			}

			// Second step: recover and leave quarantine.
			mode.update(people, r)

			if people[0].State != Recovered {
				t.Fatal("agent did not recover")
			}

			if people[0].Quarantined {
				t.Fatal("agent remained quarantined after recovery")
			}

			if people[0].InfectedCounter != 0 {
				t.Fatal("recovery counter did not reach zero")
			}

			if people[0].X != x || people[0].Y != y {
				t.Fatal("agent moved during its final quarantine step")
			}
		})
	}
}
