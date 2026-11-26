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

func TestMoveAgentAvoidsOccupiedCells(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	agents := []Agent{
		{X: 10, Y: 15, State: Normal},
		{X: 11, Y: 15, State: Normal},
	}

	for step := 0; step < 100; step++ {
		moveAgent(agents, 0, rng)

		if agents[0].X == agents[1].X &&
			agents[0].Y == agents[1].Y {
			t.Fatalf(
				"Collision at step %d: both agents at (%d, %d)",
				step, agents[0].X, agents[0].Y,
			)
		}
	}
}

func TestIsOccupied(t *testing.T) {
	agents := []Agent{
		{X: 10, Y: 15, State: Normal},
		{X: 11, Y: 15, State: Normal},
	}

	// Agent 0 should detect Agent 1
	if !isOccupied(agents, 0, 11, 15) {
		t.Error("Expected cell (11, 15) to be occupied")
	}

	// Agent 0 should not detect itself
	if isOccupied(agents, 0, 10, 15) {
		t.Error("Agent should not detect itself as an obstacle")
	}

	// An empty cell should not be occupied
	if isOccupied(agents, 0, 12, 15) {
		t.Error("Expected cell (12, 15) to be empty")
	}
}

func TestAgentStaysWhenCellOccupied(t *testing.T) {
	agents := []Agent{
		{X: 10, Y: 15, State: Normal},
		{X: 11, Y: 15, State: Normal},
	}

	// Agent 0 attempts to move right into Agent 1's cell
	tryMoveAgent(agents, 0, 1, 0)

	// Agent 0 should remain in its original position
	if agents[0].X != 10 || agents[0].Y != 15 {
		t.Errorf(
			"Expected Agent 0 to stay at (10,15), got (%d,%d)",
			agents[0].X, agents[0].Y,
		)
	}
}

func TestAgentMovesToEmptyCell(t *testing.T) {
	agents := []Agent{
		{X: 90, Y: 70, State: Normal},
		{X: 92, Y: 70, State: Normal},
	}

	// Agent 0 attempts to move right into an empty land cell
	tryMoveAgent(agents, 0, 1, 0)

	// Agent 0 should move to (91, 70)
	if agents[0].X != 91 || agents[0].Y != 70 {
		t.Errorf(
			"Expected Agent 0 at (91,70), got (%d,%d)",
			agents[0].X, agents[0].Y,
		)
	}
}
