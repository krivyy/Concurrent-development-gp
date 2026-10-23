package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
)

const (
    PopulationSize = 200
    InitialInfected = 5
    Width = 100
    Height = 65
    MaxSteps = 200
    StepSize = 1.5
    InfectionRadius = 6.0
    InfectionChance = 0.15
    RecoverySteps = 60
)

const (
	Susceptible = "susceptible"
	Infected = "infected"
	Recovered = "recovered"
)

type Agent struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	State string `json:"state"`
	InfectedCounter int `json:"-"`
}

type Frame struct {
	Step int `json:"step"`
	Agents []Agent `json:"agents"`
	Susceptible int `json:"susceptible"`
	Infected int `json:"infected"`
	Recovered int `json:"recovered"`
}

func main() {
	rng := rand.New(rand.NewSource(42))
	agents := make([]Agent, PopulationSize)

	// Create the population in random positions.
	for i := range agents {
		agents[i] = Agent{
			X: rng.Float64() * Width,
			Y: rng.Float64() * Height,
			State: Susceptible,
		}
	}

	// Infect the first few agents.
	for i := 0; i < InitialInfected; i++ {
		agents[i].State = Infected
		agents[i].InfectedCounter = RecoverySteps
	}

	// Run the serial simulation and save every frame.
	frames := make([]Frame, 0, MaxSteps+1)
	frames = append(frames, makeFrame(agents, 0))

	for step := 1; step <= MaxSteps; step++ {
		updateAgents(agents, rng)
		frames = append(frames, makeFrame(agents, step))
	}

	http.HandleFunc("/frames", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(frames)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	fmt.Println("Serial flu simulation is ready!")
	fmt.Println("Open http://localhost:8080 in your browser.")
	fmt.Println("Press Ctrl+C to stop the server.")

	if err := http.ListenAndServe("localhost:8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}

// updateAgents performs one serial simulation step.
func updateAgents(agents []Agent, rng *rand.Rand) {
	// Remember who was infected at the beginning of this step.
	oldStates := make([]string, len(agents))
	for i := range agents {
		oldStates[i] = agents[i].State
	}

	// Move agents and update recovery timers.
	for i := range agents {
		agents[i].X += (rng.Float64()*2 - 1) * StepSize
		agents[i].Y += (rng.Float64()*2 - 1) * StepSize

		// Keep agents inside the simulation area.
		agents[i].X = math.Max(0, math.Min(Width, agents[i].X))
		agents[i].Y = math.Max(0, math.Min(Height, agents[i].Y))

		if oldStates[i] == Infected {
			agents[i].InfectedCounter--
			if agents[i].InfectedCounter <= 0 {
				agents[i].State = Recovered
			}
		}
	}

	// Determine new infections without applying them immediately.
	newInfections := make([]bool, len(agents))

	for i := range agents {
		if oldStates[i] != Susceptible {
			continue
		}

		for j := range agents {
			if oldStates[j] != Infected || agents[j].State != Infected {
				continue
			}

			dx := agents[i].X - agents[j].X
			dy := agents[i].Y - agents[j].Y
			distance := math.Sqrt(dx*dx + dy*dy)

			if distance <= InfectionRadius &&
				rng.Float64() < InfectionChance {
				newInfections[i] = true
				break
			}
		}
	}

	// Apply infections after checking all contacts.
	for i, infected := range newInfections {
		if infected && agents[i].State == Susceptible {
			agents[i].State = Infected
			agents[i].InfectedCounter = RecoverySteps
		}
	}
}

func makeFrame(agents []Agent, step int) Frame {
	frame := Frame{
		Step: step,
		Agents: append([]Agent(nil), agents...),
	}

	for _, agent := range agents {
		switch agent.State {
		case Susceptible:
			frame.Susceptible++
		case Infected:
			frame.Infected++
		case Recovered:
			frame.Recovered++
		}
	}

	return frame
}
