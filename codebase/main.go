//Names: Shadrach, Adam, Isabel, Terry
//License: GNU v3

package main

import (
	"fmt"
	"math/rand"
)

const GridSize = 5 //5x5

const(
	Healthy = 0
	Sick = 1
	Recovered = 2
)

// dot knows if it is at either x or y
type Dot struct {
	X int
	Y int
}

func main() {
	fmt.Println("Start")

	var dots []Dot //list of people represented as dots

	for i := 0; i < 5; i++ { //5 people generated and plotted on the grid
		newDot := Dot{
			X: rand.Intn(GridSize),
			Y: rand.Intn(GridSize),
		}
		dots = append(dots, newDot)
		State: Healthy,
	}
	dots[0].State = Sick

	for tick := 0; tick < 5; tick++ { //5 ticks
		fmt.Printf("\n--- Tick %d ---\n", tick)

		for i := 0; i < len(dots); i++ {
			dx := rand.Intn(3) - 1 // Picks -1, 0, or 1 and dot can move right left up and down
			dy := rand.Intn(3) - 1

			dots[i].X = dots[i].X + dx
			dots[i].Y = dots[i].Y + dy

			if dots[i].X < 0 { //they csn not leave the confines of the grid
				dots[i].X = 0
			}
			if dots[i].X >= GridSize {
				dots[i].X = GridSize - 1
			}
			if dots[i].Y < 0 {
				dots[i].Y = 0
			}
			if dots[i].Y >= GridSize {
				dots[i].Y = GridSize - 1
			}
			fmt.Printf("Person %d is located on the grid at X:%d, Y:%d\n", i, dots[i].X, dots[i].Y) //print the dot
		}
	}
}
