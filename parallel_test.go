package main

import (
	"math/rand"
	"testing"
)

func TestParallelSimulation(t *testing.T) {
	result := runSimulation("parallel", 12345)

	if len(result.Frames) != MaxSteps+1 {
		t.Fatalf(
			"expected %d frames, got %d",
			MaxSteps+1,
			len(result.Frames),
		)
	}

	for _, frame := range result.Frames {
		if len(frame.Agents) != PopulationSize {
			t.Fatalf(
				"step %d: expected %d agents, got %d",
				frame.Step,
				PopulationSize,
				len(frame.Agents),
			)
		}

		seen := make(map[cell]bool, len(frame.Agents))

		for _, a := range frame.Agents {
			p := cell{a.X, a.Y}

			if seen[p] {
				t.Fatalf(
					"step %d: overlapping agents at (%d,%d)",
					frame.Step,
					a.X,
					a.Y,
				)
			}

			seen[p] = true

			if !onAustralia(
				float64(a.X)+0.5,
				float64(a.Y)+0.5,
			) {
				t.Fatalf(
					"step %d: agent off land at (%d,%d)",
					frame.Step,
					a.X,
					a.Y,
				)
			}

			switch a.State {
			case Normal, Infected, Asymptomatic, Recovered:
			default:
				t.Fatalf(
					"step %d: invalid health state %q",
					frame.Step,
					a.State,
				)
			}
		}

		total := frame.Normal +
			frame.Infected +
			frame.Asymptomatic +
			frame.Recovered

		if total != PopulationSize {
			t.Fatalf(
				"step %d: health totals do not equal population",
				frame.Step,
			)
		}
	}
}

func TestParallelRecovery(t *testing.T) {
	agents := []Agent{
		{
			X:               20,
			Y:               18,
			State:           Infected,
			InfectedCounter: 1,
			Quarantined:     true,
		},
		{
			X:               22,
			Y:               18,
			State:           Asymptomatic,
			InfectedCounter: 2,
			Quarantined:     true,
		},
		{
			X:     24,
			Y:     18,
			State: Recovered,
		},
	}

	rng := rand.New(rand.NewSource(5))
	updateAgentsParallel(agents, rng)

	if agents[0].State != Recovered ||
		agents[0].Quarantined ||
		agents[0].InfectedCounter != 0 {

		t.Fatalf(
			"agent 0 did not recover correctly: %+v",
			agents[0],
		)
	}

	if agents[1].State != Asymptomatic ||
		!agents[1].Quarantined ||
		agents[1].InfectedCounter != 1 {

		t.Fatalf(
			"agent 1 recovered too early: %+v",
			agents[1],
		)
	}

	if agents[0].X != 20 ||
		agents[0].Y != 18 ||
		agents[1].X != 22 ||
		agents[1].Y != 18 {

		t.Fatal("quarantined agents moved during recovery")
	}
}

func TestParallelEmptyPopulation(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	updateAgentsParallel(nil, rng)
}

func TestBothModesStartIdentically(t *testing.T) {
	sequential := runSimulation("sequential", 42)
	parallel := runSimulation("parallel", 42)

	a := sequential.Frames[0].Agents
	b := parallel.Frames[0].Agents

	for i := range a {
		if a[i] != b[i] {
			t.Fatalf(
				"initial agent %d differs between modes",
				i,
			)
		}
	}
}
