// Name: Shadrach Oboh
// Branch: SO
// Concurrent Development - Flu Simulation on a Grid (SIR Model)
// License: GNU General Public License v3

package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// Simulation settings
const (
	GridWidth            = 192
	GridHeight           = 144
	PopulationSize       = 1000
	InitialInfected      = 5
	MaxSteps             = 250
	InfectionChance      = 0.30
	RecoverySteps        = 30
	VaccinationRate      = 0.25
	AsymptomaticRate     = 0.30
	VaccineRiskReduction = 0.80
)

// Health states
const (
	Normal       = "normal"
	Infected     = "infected"
	Asymptomatic = "asymptomatic"
	Recovered    = "recovered"
)

// Simplified Australia outline
var AustraliaOutline = []Point{
	{0.36, 0.08}, {0.43, 0.09}, {0.49, 0.13}, {0.56, 0.14}, {0.62, 0.19},
	{0.64, 0.28}, {0.70, 0.31}, {0.76, 0.31}, {0.82, 0.37}, {0.89, 0.41},
	{0.91, 0.49}, {0.88, 0.56}, {0.84, 0.62}, {0.80, 0.69}, {0.78, 0.77},
	{0.72, 0.81}, {0.67, 0.84}, {0.63, 0.90}, {0.57, 0.91}, {0.53, 0.86},
	{0.48, 0.85}, {0.43, 0.81}, {0.36, 0.82}, {0.31, 0.78}, {0.26, 0.76},
	{0.22, 0.70}, {0.17, 0.67}, {0.14, 0.61}, {0.16, 0.55}, {0.13, 0.49},
	{0.15, 0.43}, {0.20, 0.39}, {0.22, 0.32}, {0.27, 0.28}, {0.29, 0.21},
	{0.34, 0.17},
}

var TasmaniaOutline = []Point{
	{0.70, 0.92}, {0.74, 0.91}, {0.77, 0.94},
	{0.75, 0.98}, {0.71, 0.97},
}

type Point struct {
	X, Y float64
}

// Agent represents a person on the grid
type Agent struct {
	X               int    `json:"x"`
	Y               int    `json:"y"`
	State           string `json:"state"`
	Vaccinated      bool   `json:"vaccinated"`
	Quarantined     bool   `json:"quarantined"`
	InfectedCounter int    `json:"-"`
}

// Frame represents a simulation snapshot
type Frame struct {
	Step         int     `json:"step"`
	Agents       []Agent `json:"agents"`
	Normal       int     `json:"normal"`
	Infected     int     `json:"infected"`
	Recovered    int     `json:"recovered"`
	Asymptomatic int     `json:"asymptomatic"`
	Vaccinated   int     `json:"vaccinated"`
	Quarantined  int     `json:"quarantined"`
	GridWidth    int     `json:"gridWidth"`
	GridHeight   int     `json:"gridHeight"`
}

// Contains frames and calculation time for a simulation.
type SimulationResult struct {
	Frames            []Frame `json:"frames"`
	CalculationMillis float64 `json:"calculationMillis"`
	Mode              string  `json:"mode"`
}

// Runs either the sequential or parallel simulation.
// Both modes use the same seed to create identical
// starting populations.
func runSimulation(mode string, seed int64) SimulationResult {

	rng := rand.New(rand.NewSource(seed))
	agents := make([]Agent, PopulationSize)
	landCells := make([]Point, 0)

	// Find valid land positions.
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			if onAustralia(float64(x)+0.5, float64(y)+0.5) {
				landCells = append(
					landCells,
					Point{float64(x), float64(y)},
				)
			}
		}
	}

	// Place agents without overlapping.
	placeAgents(agents, landCells, rng)

	// Vaccinate approximately 25%.
	vaccinationCount := (PopulationSize*25 + 50) / 100

	for _, i := range rng.Perm(PopulationSize)[:vaccinationCount] {
		agents[i].Vaccinated = true
	}

	// Infect the initial agents.
	for i := 0; i < InitialInfected && i < PopulationSize; i++ {
		agents[i].State = infectedState(rng)
		agents[i].InfectedCounter = RecoverySteps
		agents[i].Quarantined = rng.Float64() < 0.70
	}

	// Store simulation frames.
	frames := make([]Frame, 0, MaxSteps+1)
	frames = append(frames, makeFrame(agents, 0))

	// Start the performance timer.
	start := time.Now()

	for step := 1; step <= MaxSteps; step++ {

		if mode == "parallel" {
			updateAgentsParallel(agents, rng)
		} else {
			updateAgents(agents, rng)
		}

		frames = append(frames, makeFrame(agents, step))
	}

	duration := time.Since(start)

	return SimulationResult{
		Frames:            frames,
		CalculationMillis: float64(duration.Nanoseconds()) / 1e6,
		Mode:              mode,
	}
}

func main() {

	// Use the same starting seed for both modes.
	seed := time.Now().UnixNano()

	// Generate sequential results.
	sequential := runSimulation("sequential", seed)

	// Generate parallel results.
	parallel := runSimulation("parallel", seed)

	// Return the frames for the selected mode.
	http.HandleFunc("/frames", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		if r.URL.Query().Get("mode") == "parallel" {
			_ = json.NewEncoder(w).Encode(parallel.Frames)
		} else {
			_ = json.NewEncoder(w).Encode(sequential.Frames)
		}
	})

	// Return performance information.
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"sequentialMs": sequential.CalculationMillis,
			"parallelMs":   parallel.CalculationMillis,
			"population":   PopulationSize,
			"gridWidth":    GridWidth,
			"gridHeight":   GridHeight,
			"steps":        MaxSteps,
		})
	})

	// Serve the webpage.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	fmt.Println("==================================================")
	fmt.Println(" Australia Flu Simulation - Sequential and Parallel")
	fmt.Println("==================================================")

	fmt.Printf(" Grid: %d x %d | Population: %d\n",
		GridWidth, GridHeight, PopulationSize)

	fmt.Printf(" Sequential calculation: %.2f ms\n",
		sequential.CalculationMillis)

	fmt.Printf(" Parallel calculation:   %.2f ms\n",
		parallel.CalculationMillis)

	fmt.Println(" Running on: http://localhost:8080")
	fmt.Println(" Press Ctrl+C to stop the server")
	fmt.Println("==================================================")

	if err := http.ListenAndServe("localhost:8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}

// Place agents on unique land cells.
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
	}
}

// Check whether a cell is occupied.
func isOccupied(agents []Agent, movingIndex, x, y int) bool {

	for i, agent := range agents {
		if i == movingIndex {
			continue
		}

		if agent.X == x && agent.Y == y {
			return true
		}
	}

	return false
}

// Attempt to move an agent.
func tryMoveAgent(agents []Agent, movingIndex, dx, dy int) {

	agent := &agents[movingIndex]

	nx := agent.X + dx
	ny := agent.Y + dy

	if nx >= 0 && nx < GridWidth &&
		ny >= 0 && ny < GridHeight &&
		onAustralia(float64(nx)+0.5, float64(ny)+0.5) &&
		!isOccupied(agents, movingIndex, nx, ny) {

		agent.X, agent.Y = nx, ny
	}
}

// Random agent movement.
func moveAgent(agents []Agent, movingIndex int, rng *rand.Rand) {

	dx := rng.Intn(3) - 1
	dy := rng.Intn(3) - 1

	tryMoveAgent(agents, movingIndex, dx, dy)
}

// Sequential simulation update.
// This preserves the original sequential behaviour.
func updateAgents(agents []Agent, rng *rand.Rand) {

	// Remember health states at the start.
	oldStates := make([]string, len(agents))

	for i := range agents {
		oldStates[i] = agents[i].State
	}

	// STEP A: Movement and recovery.
	for i := range agents {

		if agents[i].Quarantined {

			if oldStates[i] == Infected ||
				oldStates[i] == Asymptomatic {

				agents[i].InfectedCounter--

				if agents[i].InfectedCounter <= 0 {
					agents[i].State = Recovered
					agents[i].Quarantined = false
				}
			}

			continue
		}

		moveAgent(agents, i, rng)

		if oldStates[i] == Infected ||
			oldStates[i] == Asymptomatic {

			agents[i].InfectedCounter--

			if agents[i].InfectedCounter <= 0 {
				agents[i].State = Recovered
				agents[i].Quarantined = false
			}
		}
	}

	// STEP B: Sequential infection detection.
	newInfections := make([]bool, len(agents))

	for i := range agents {

		if oldStates[i] != Normal {
			continue
		}

		for j := range agents {

			if oldStates[j] != Infected &&
				oldStates[j] != Asymptomatic {
				continue
			}

			distX := abs(agents[i].X - agents[j].X)
			distY := abs(agents[i].Y - agents[j].Y)

			if distX <= 1 && distY <= 1 {

				chance := InfectionChance

				if agents[i].Vaccinated {
					chance *= 1 - VaccineRiskReduction
				}

				if oldStates[j] == Asymptomatic {
					chance *= 0.65
				}

				if rng.Float64() < chance {
					newInfections[i] = true
					break
				}
			}
		}
	}

	// STEP C: Apply infections.
	for i, infected := range newInfections {

		if infected && agents[i].State == Normal {

			agents[i].State = infectedState(rng)
			agents[i].InfectedCounter = RecoverySteps

			quarantineChance := 0.70

			if agents[i].State == Asymptomatic {
				quarantineChance = 0.15
			}

			agents[i].Quarantined =
				rng.Float64() < quarantineChance
		}
	}
}

func infectedState(rng *rand.Rand) string {

	if rng.Float64() < AsymptomaticRate {
		return Asymptomatic
	}

	return Infected
}

// Check if a point is inside Australia.
func onAustralia(x, y float64) bool {
	return inPolygon(x, y, AustraliaOutline) ||
		inPolygon(x, y, TasmaniaOutline)
}

// Polygon collision calculation.
func inPolygon(x, y float64, outline []Point) bool {

	inside := false

	for i, j := 0, len(outline)-1; i < len(outline); j, i = i, i+1 {

		xi, yi := outline[i].X*GridWidth, outline[i].Y*GridHeight
		xj, yj := outline[j].X*GridWidth, outline[j].Y*GridHeight

		if (yi > y) != (yj > y) &&
			x < (xj-xi)*(y-yi)/(yj-yi)+xi {

			inside = !inside
		}
	}

	return inside
}

// Absolute value helper used by both simulation modes.
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Create a snapshot of all agents.
func makeFrame(agents []Agent, step int) Frame {

	frame := Frame{
		Step:       step,
		Agents:     append([]Agent(nil), agents...),
		GridWidth:  GridWidth,
		GridHeight: GridHeight,
	}

	for _, a := range agents {

		switch a.State {
		case Normal:
			frame.Normal++
		case Infected:
			frame.Infected++
		case Asymptomatic:
			frame.Asymptomatic++
		case Recovered:
			frame.Recovered++
		}

		if a.Vaccinated {
			frame.Vaccinated++
		}

		if a.Quarantined {
			frame.Quarantined++
		}
	}

	return frame
}
