package main

import (
	"math/rand"
	"testing"
)

func TestPopulationCount(t *testing.T) {
	agents := make([]Agent, PopulationSize)

	for i := range agents {
		agents[i].State = Susceptible
	}

	agents[0].State = Infected
	agents[1].State = Infected
	agents[2].State = Recovered

	frame := makeFrame(agents, 0)

	total := frame.Susceptible + frame.Infected + frame.Recovered
	if total != PopulationSize {
		t.Errorf("Expected %d agents, but got %d", PopulationSize, total)
	}

	if frame.Susceptible != 147 {
		t.Errorf("Expected 147 susceptible, got %d", frame.Susceptible)
	}

	if frame.Infected != 2 {
		t.Errorf("Expected 2 infected, got %d", frame.Infected)
	}

	if frame.Recovered != 1 {
		t.Errorf("Expected 1 recovered, got %d", frame.Recovered)
	}
}

func TestPopulationRemainsConstant(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	agents := make([]Agent, PopulationSize)

	for i := range agents {
		agents[i].State = Susceptible
		agents[i].X = 20
		agents[i].Y = 15
	}
	agents[0].State = Infected
	agents[0].InfectedCounter = RecoverySteps

	for step := 1; step <= 100; step++ {
		updateAgents(agents, rng)

		frame := makeFrame(agents, step)

		total := frame.Susceptible + frame.Infected + frame.Recovered

		if total != PopulationSize {
			t.Errorf("Step %d: expected %d agents, got %d",
				step, PopulationSize, total)
		}
	}
}
