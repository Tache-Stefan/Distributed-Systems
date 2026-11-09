package main

import (
	"bufio"
	"fmt"
	"os"
	"math"
)

type Point struct {
	X float64
	Y float64
}

func dist(p1 Point, p2 Point) float64 {
	return math.Sqrt((p2.X - p1.X) * (p2.X - p1.X) + (p2.Y - p1.Y) * (p2.Y - p1.Y))
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("File open error: ", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var n int
	if scanner.Scan() {
		fmt.Sscanf(scanner.Text(), "%d", &n)
	}

	robots := make([]Point, n)
	for i := range n {
		if scanner.Scan() {
			fmt.Sscanf(scanner.Text(), "%f %f", &robots[i].X, &robots[i].Y)
		}
	}

	const radius float64 = 15.0
	const merge float64 = 0.0001
	const maxIter int = 1000

	for iter := 1; iter < maxIter; iter++ {
		newPositions := make([]Point, n)

		for i := range robots {
			sumX := robots[i].X
			sumY := robots[i].Y
			neighbours := 1

			for j := range robots {
				if i != j && dist(robots[i], robots[j]) <= radius {
					sumX += robots[j].X
					sumY += robots[j].Y
					neighbours++
				}
			}

			newPositions[i] = Point{
				X: sumX / float64(neighbours),
				Y: sumY / float64(neighbours),
			}
		}

		robots = newPositions

		unique := make([]Point, 0)
		for _, robot := range robots {
			merged := false

			for _, u := range unique {
				if dist(robot, u) <= merge {
					merged = true
					break
				}
			}

			if !merged {
				unique = append(unique, robot)
			}
		}

		robots = unique

		if len(robots) == 1 {
			fmt.Printf("Rendezvous found at (%f, %f)\n", robots[0].X, robots[0].Y)
			return
		}
	}

	fmt.Printf("No rendezvous found\n")
}
