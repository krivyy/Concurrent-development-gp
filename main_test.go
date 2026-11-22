package main

import (
	"math/rand"
	"testing"
)

func TestUniqueAgentPositions(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	agents := make([]Agent, 3)

	landCells := []Point{
		{10, 15},
		{12, 15},
		{14, 15},
	}

	placeAgents(agents, landCells, rng)

	for i := 0; i < len(agents); i++ {
		for j := i + 1; j < len(agents); j++ {
			if agents[i].X == agents[j].X &&
				agents[i].Y == agents[j].Y {
				t.Errorf("Agent %d and Agent %d occupy the same cell", i, j)
			}
		}
	}
}
