package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
	Crashed   bool
}

func diameter(adj [][]int) int {
	n := len(adj)
	diam := 0
	for src := 0; src < n; src++ {
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[src] = 0
		queue := []int{src}

		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}

		for _, d := range dist {
			if d == -1 {
				return -1
			}
			if d > diam {
				diam = d
			}
		}
	}
	return diam
}

func main() {
	rand.Seed(time.Now().UnixNano())
	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		return
	}

	firstLine := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(firstLine[0])
	s, _ := strconv.Atoi(firstLine[1])

	if !scanner.Scan() {
		return
	}
	tokensStr := strings.Fields(scanner.Text())

	nodes := make([]Node, n)
	adj := make([][]int, n)

	for i := 0; i < n; i++ {
		val, _ := strconv.Atoi(tokensStr[i])
		mem := make(Memory)
		mem[Info{ID: i, Value: val}] = struct{}{}
		nodes[i] = Node{
			ID:      i,
			M:       mem,
			Crashed: false,
		}
	}

	// Adjacency list
	for i := 0; i < n; i++ {
		if !scanner.Scan() {
			break
		}
		neighStr := strings.Fields(scanner.Text())
		for _, ns := range neighStr {
			v, err := strconv.Atoi(ns)
			if err == nil && v >= 0 && v < n {
				nodes[i].Neighbors = append(nodes[i].Neighbors, v)
				adj[i] = append(adj[i], v)
			}
		}
	}

	diam := diameter(adj)
	if diam == -1 {
		fmt.Println("Graph not strongly connected!")
		return
	}

	t := 0
	maxRounds := (s + 1) * diam
	crashedCount := 0

	for {
		inbox := make([]Memory, n)
		for i := 0; i < n; i++ {
			inbox[i] = make(Memory)
		}

		for i := 0; i < n; i++ {
			if nodes[i].Crashed {
				continue
			}

			if crashedCount < s && rand.Float64() < 0.15 {
				nodes[i].Crashed = true
				crashedCount++
				continue
			}

			for _, neigh := range nodes[i].Neighbors {
				for info := range nodes[i].M {
					inbox[neigh][info] = struct{}{}
				}
			}
		}

		for i := 0; i < n; i++ {
			if !nodes[i].Crashed {
				for info := range inbox[i] {
					nodes[i].M[info] = struct{}{}
				}
			}
		}

		if t > maxRounds {
			break
		}

		t++
	}

	fmt.Printf("Graph diameter: %d\n", diam)
	fmt.Printf("Stopping iteration: %d\n", t)

	var correctNode *Node
	for i := 0; i < n; i++ {
		if !nodes[i].Crashed {
			correctNode = &nodes[i]
			break
		}
	}

	if correctNode == nil {
		fmt.Println("No correct nodes remaining.")
		return
	}

	var result []Info
	for info := range correctNode.M {
		result = append(result, info)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	fmt.Print("Final memory: ")
	for i, item := range result {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("(%d, %d)", item.ID, item.Value)
	}
	fmt.Println()
}
