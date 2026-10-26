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
	GridWidth       = 40
	GridHeight      = 30
	PopulationSize  = 150
	InitialInfected = 5
	MaxSteps        = 250
	InfectionChance = 0.30 // 30% chance to transmit flu on contact
	RecoverySteps   = 30   // Number of steps until recovered
)

// Health states
const (
	Normal    = "normal"
	Infected  = "infected"
	Recovered = "recovered"
)

// Agent represents one person located on the grid
type Agent struct {
	X               int    `json:"x"`
	Y               int    `json:"y"`
	State           string `json:"state"`
	InfectedCounter int    `json:"-"`
}

// Frame stores a snapshot of the grid at each step
type Frame struct {
	Step       int     `json:"step"`
	Agents     []Agent `json:"agents"`
	Normal     int     `json:"normal"`
	Infected   int     `json:"infected"`
	Recovered  int     `json:"recovered"`
	GridWidth  int     `json:"gridWidth"`
	GridHeight int     `json:"gridHeight"`
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	agents := make([]Agent, PopulationSize)

	// 1. Place people randomly on the grid
	for i := range agents {
		agents[i] = Agent{
			X:     rng.Intn(GridWidth),
			Y:     rng.Intn(GridHeight),
			State: Normal,
		}
	}

	// 2. Infect the initial people
	for i := 0; i < InitialInfected && i < PopulationSize; i++ {
		agents[i].State = Infected
		agents[i].InfectedCounter = RecoverySteps
	}

	// 3. Pre-compute simulation frames
	frames := make([]Frame, 0, MaxSteps+1)
	frames = append(frames, makeFrame(agents, 0))

	for step := 1; step <= MaxSteps; step++ {
		updateAgents(agents, rng)
		frames = append(frames, makeFrame(agents, step))
	}

	// 4. Web server to show the graphic visualization
	http.HandleFunc("/frames", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(frames)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	fmt.Println("==================================================")
	fmt.Println("  Flu Grid Simulation (SO Branch - Shadrach Oboh)")
	fmt.Println("  Running on: http://localhost:8080")
	fmt.Println("  Press Ctrl+C to stop the server")
	fmt.Println("==================================================")

	if err := http.ListenAndServe("localhost:8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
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
		// Random step in Moore neighborhood (-1, 0, or 1 in X and Y)
		dx := rng.Intn(3) - 1
		dy := rng.Intn(3) - 1

		nx := agents[i].X + dx
		ny := agents[i].Y + dy

		// Stay within grid boundaries
		if nx < 0 {
			nx = 0
		} else if nx >= GridWidth {
			nx = GridWidth - 1
		}

		if ny < 0 {
			ny = 0
		} else if ny >= GridHeight {
			ny = GridHeight - 1
		}

		agents[i].X = nx
		agents[i].Y = ny

		// Progress recovery for sick people
		if oldStates[i] == Infected {
			agents[i].InfectedCounter--
			if agents[i].InfectedCounter <= 0 {
				agents[i].State = Recovered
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

		// Check proximity to any infected person
		for j := range agents {
			if oldStates[j] != Infected {
				continue
			}

			// Distance on the grid (Chebyshev distance <= 1 means same or adjacent cell)
			distX := abs(agents[i].X - agents[j].X)
			distY := abs(agents[i].Y - agents[j].Y)

			if distX <= 1 && distY <= 1 {
				if rng.Float64() < InfectionChance {
					newInfections[i] = true
					break // Person caught it, move to next person
				}
			}
		}
	}

	// Step C: Apply new infections
	for i, infected := range newInfections {
		if infected && agents[i].State == Normal {
			agents[i].State = Infected
			agents[i].InfectedCounter = RecoverySteps
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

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
		case Recovered:
			frame.Recovered++
		}
	}

	return frame
}
