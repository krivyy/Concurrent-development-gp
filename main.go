// Name: Shadrach Oboh
// Branch: SO
// Concurrent Development - Flu Simulation on a Grid (SIR Model)
// License: GNU General Public License v3

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"os"
	"runtime"
	"sort"
	"sync"
	"time"
)

// Simulation settings
const (
	PopulationSize       = 100000
	InitialInfected      = 25
	MaxSteps             = 350
	InfectionChance      = 0.30 // 30% chance to transmit flu on contact
	RecoverySteps        = 75   // Number of steps until recovered
	VaccinationRate      = 0.25 // Share of the population vaccinated at the start
	AsymptomaticRate     = 0.30
	VaccineRiskReduction = 0.80
)

// Benchmark mode uses a larger grid; normal simulation dimensions are unchanged.
var GridWidth, GridHeight = 443, 582

// Health states
const (
	Normal       = "normal"
	Infected     = "infected"
	Asymptomatic = "asymptomatic"
	Recovered    = "recovered"
)

// Cell codes sent to the browser, one byte per grid cell (same order as the colours in index.html)
const (
	CellOcean byte = iota
	CellLand
	CellNormal
	CellVaccinated
	CellInfected
	CellAsymptomatic
	CellRecovered
)

// IrelandOutline is a normalized (0..1) outline of Ireland, read from ireland.json.
var IrelandOutline = loadOutline("ireland.json")

// landMask[y*GridWidth+x] is true if cell (x, y) is land.
// The coastline never changes, so this is worked out once at startup
// instead of running the point-in-polygon test on every move.
var landMask = buildLandMask()

// occupied[y*GridWidth+x] says who is standing in cell (x, y):
// 0 means empty, otherwise it is the person's index + 1.
// It is kept up to date whenever someone is placed or moves, so checking a
// cell is one lookup instead of looping over every person.
var occupied = make([]int, GridWidth*GridHeight)

// The current state of the simulation. The page asks for one step at a time,
// so these live between requests. mu stops two requests running a step at once.
var (
	agents []Agent
	step   int
	rng    = rand.New(rand.NewSource(time.Now().UnixNano()))
	mu     sync.Mutex
)

type Point struct{ X, Y float64 }

// Agent represents one person located on the grid
type Agent struct {
	X               int    `json:"x"`
	Y               int    `json:"y"`
	State           string `json:"state"`
	Vaccinated      bool   `json:"vaccinated"`
	Quarantined     bool   `json:"quarantined"`
	InfectedCounter int    `json:"-"`
}

// Frame holds the counts for one step (sent to the page with each step)
type Frame struct {
	Step         int `json:"step"`
	Normal       int `json:"normal"`
	Infected     int `json:"infected"`
	Recovered    int `json:"recovered"`
	Asymptomatic int `json:"asymptomatic"`
	Vaccinated   int `json:"vaccinated"`
	Quarantined  int `json:"quarantined"`
	GridWidth    int `json:"gridWidth"`
	GridHeight   int `json:"gridHeight"`

	Mode    string `json:"mode"`    // "serial" or "parallel", shown on the page
	Workers int    `json:"workers"` // how many workers run each step
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "benchmark" || os.Args[1] == "benchmark-worker") {
		if err := benchmarkCommand(os.Args[1], os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "Benchmark error:", err)
			os.Exit(1)
		}
		return
	}
	useParallel := flag.Bool("parallel", false, "run the parallel version")
	flag.Parse()

	reset()

	// Each request to /frame returns the grid as one byte per cell.
	// ?action=next advances one step, ?action=restart starts again.
	http.HandleFunc("/frame", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		switch r.URL.Query().Get("action") {
		case "next":
			if step >= MaxSteps {
				reset()
			} else {
				if *useParallel {
					updateAgentsParallel(agents, rng)
				} else {
					updateAgents(agents, rng)
				}
				step++
			}
		case "restart":
			reset()
		}

		cells, frame := makeFrame(agents, step)
		frame.Mode, frame.Workers = "serial", 1
		if *useParallel {
			// The parallel version starts one worker per CPU core (GOMAXPROCS)
			frame.Mode, frame.Workers = "parallel", runtime.GOMAXPROCS(0)
		}
		statsJSON, _ := json.Marshal(frame)
		w.Header().Set("X-Stats", string(statsJSON))
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(cells)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	fmt.Println("==================================================")
	fmt.Println("  Flu Simulation Across Ireland")
	if *useParallel {
		fmt.Printf("  Mode: parallel (%d workers)\n", runtime.GOMAXPROCS(0))
	} else {
		fmt.Println("  Mode: serial")
	}
	fmt.Println("  Running on: http://localhost:8080")
	fmt.Println("  Press Ctrl+C to stop the server")
	fmt.Println("==================================================")

	if err := http.ListenAndServe("localhost:8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}

// reset places, vaccinates and infects a fresh population.
func reset() {
	step = 0
	agents = make([]Agent, PopulationSize)
	for i := range occupied {
		occupied[i] = 0
	}

	landCells := make([]Point, 0)
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			if isLand(x, y) {
				landCells = append(landCells, Point{float64(x), float64(y)})
			}
		}
	}

	// Place the population on land cells only.
	placeAgents(agents, landCells, rng)

	// Vaccinate a randomly selected share of the population.
	vaccinationCount := int(math.Round(PopulationSize * VaccinationRate))
	for _, i := range rng.Perm(PopulationSize)[:vaccinationCount] {
		agents[i].Vaccinated = true
	}

	// Infect the initial people.
	for i := 0; i < InitialInfected && i < PopulationSize; i++ {
		agents[i].State = infectedState(rng)
		agents[i].InfectedCounter = RecoverySteps
		agents[i].Quarantined = rng.Float64() < 0.70
	}
}

func placeAgents(agents []Agent, landCells []Point, rng *rand.Rand) {
	if len(agents) > len(landCells) {
		panic("Not enough land cells for all agents")
	}

	positions := rng.Perm(len(landCells))

	for i := range agents {
		cell := landCells[positions[i]]

		agents[i] = Agent{
			X:     int(cell.X),
			Y:     int(cell.Y),
			State: Normal,
		}
		occupied[agents[i].Y*GridWidth+agents[i].X] = i + 1
	}
}

func isOccupied(x, y int) bool {
	return occupied[y*GridWidth+x] != 0
}

func tryMoveAgent(agents []Agent, movingIndex, dx, dy int) {
	agent := &agents[movingIndex]

	nx := agent.X + dx
	ny := agent.Y + dy

	if nx >= 0 && nx < GridWidth &&
		ny >= 0 && ny < GridHeight &&
		isLand(nx, ny) &&
		!isOccupied(nx, ny) {

		occupied[agent.Y*GridWidth+agent.X] = 0     // leave the old cell
		occupied[ny*GridWidth+nx] = movingIndex + 1 // take the new cell
		agent.X, agent.Y = nx, ny
	}
}

func moveAgent(agents []Agent, movingIndex int, rng *rand.Rand) {
	dx := rng.Intn(3) - 1
	dy := rng.Intn(3) - 1

	tryMoveAgent(agents, movingIndex, dx, dy)
}

// updateAgents handles movement, contagion, and recovery for one step
func updateAgents(agents []Agent, rng *rand.Rand) {
	// Remember who was infected at the start of this step
	oldStates := make([]string, len(agents))
	for i := range agents {
		oldStates[i] = agents[i].State
	}

	// Step A: Move people on the grid
	for i := range agents {
		// Quarantined people remain at home. Other people move only to land cells.
		if agents[i].Quarantined {
			if oldStates[i] == Infected || oldStates[i] == Asymptomatic {
				agents[i].InfectedCounter--
				if agents[i].InfectedCounter <= 0 {
					agents[i].State = Recovered
					agents[i].Quarantined = false
				}
			}
			continue
		}
		moveAgent(agents, i, rng)
		// Progress recovery for sick people
		if oldStates[i] == Infected || oldStates[i] == Asymptomatic {
			agents[i].InfectedCounter--
			if agents[i].InfectedCounter <= 0 {
				agents[i].State = Recovered
				agents[i].Quarantined = false
			}
		}
	}

	// Step B: Check for flu transmission between people on the grid
	newInfections := make([]bool, len(agents))

	for i := range agents {
		// Only normal (healthy) people can catch the flu
		if oldStates[i] != Normal {
			continue
		}

		// Check the 8 cells around this person for sick neighbours
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				x := agents[i].X + dx
				y := agents[i].Y + dy
				if x < 0 || x >= GridWidth || y < 0 || y >= GridHeight {
					continue
				}

				j := occupied[y*GridWidth+x] - 1 // who is in that cell (-1 = nobody)
				if j < 0 || (oldStates[j] != Infected && oldStates[j] != Asymptomatic) {
					continue
				}

				chance := InfectionChance
				if agents[i].Vaccinated {
					chance *= 1 - VaccineRiskReduction
				}
				if oldStates[j] == Asymptomatic {
					chance *= 0.65
				}
				if rng.Float64() < chance {
					newInfections[i] = true // once caught, it stays caught
				}
			}
		}
	}

	// Step C: Apply new infections
	for i, infected := range newInfections {
		if infected && agents[i].State == Normal {
			agents[i].State = infectedState(rng)
			agents[i].InfectedCounter = RecoverySteps
			quarantineChance := 0.70
			if agents[i].State == Asymptomatic {
				quarantineChance = 0.15
			}
			agents[i].Quarantined = rng.Float64() < quarantineChance
		}
	}
}

func infectedState(rng *rand.Rand) string {
	if rng.Float64() < AsymptomaticRate {
		return Asymptomatic
	}
	return Infected
}

// loadOutline reads a list of [x, y] points (each between 0 and 1) from a JSON file.
func loadOutline(path string) []Point {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var raw [][2]float64
	if err := json.Unmarshal(data, &raw); err != nil {
		panic(err)
	}
	outline := make([]Point, len(raw))
	for i, p := range raw {
		outline[i] = Point{p[0], p[1]}
	}
	return outline
}

// buildLandMask works out which cells are land, one row at a time:
// it finds where the row crosses the coastline, then marks the cells
// between each pair of crossings as land (same idea as the even/odd test).
func buildLandMask() []bool {
	mask := make([]bool, GridWidth*GridHeight)
	for y := 0; y < GridHeight; y++ {
		cy := float64(y) + 0.5 // centre of the row
		crossings := []float64{}
		for i, j := 0, len(IrelandOutline)-1; i < len(IrelandOutline); j, i = i, i+1 {
			xi, yi := IrelandOutline[i].X*float64(GridWidth), IrelandOutline[i].Y*float64(GridHeight)
			xj, yj := IrelandOutline[j].X*float64(GridWidth), IrelandOutline[j].Y*float64(GridHeight)
			if (yi > cy) != (yj > cy) {
				crossings = append(crossings, (xj-xi)*(cy-yi)/(yj-yi)+xi)
			}
		}
		sort.Float64s(crossings)
		for k := 0; k+1 < len(crossings); k += 2 {
			for x := 0; x < GridWidth; x++ {
				cx := float64(x) + 0.5 // centre of the cell
				if cx >= crossings[k] && cx < crossings[k+1] {
					mask[y*GridWidth+x] = true
				}
			}
		}
	}
	return mask
}

// isLand looks up whether cell (x, y) is land. The caller must make sure
// (x, y) is inside the grid.
func isLand(x, y int) bool {
	return landMask[y*GridWidth+x]
}

// makeFrame turns the grid into one byte per cell (for the page to draw) and counts each group.
func makeFrame(agents []Agent, step int) ([]byte, Frame) {
	cells := make([]byte, GridWidth*GridHeight)
	for i, land := range landMask {
		if land {
			cells[i] = CellLand
		}
	}

	frame := Frame{Step: step, GridWidth: GridWidth, GridHeight: GridHeight}
	for _, a := range agents {
		code := CellNormal
		switch a.State {
		case Normal:
			frame.Normal++
			if a.Vaccinated {
				code = CellVaccinated
			}
		case Infected:
			frame.Infected++
			code = CellInfected
		case Asymptomatic:
			frame.Asymptomatic++
			code = CellAsymptomatic
		case Recovered:
			frame.Recovered++
			code = CellRecovered
		}
		if a.Vaccinated {
			frame.Vaccinated++
		}
		if a.Quarantined {
			frame.Quarantined++
		}
		cells[a.Y*GridWidth+a.X] = code
	}
	return cells, frame
}
