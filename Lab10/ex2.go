package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
)

const eps = 1e-4

type Edge struct {
	U int
	V int
}

type RoundTask struct {
	Stop    bool
	Partner int
}

type Node struct {
	ID     int
	Value  float64
	Chans  []chan float64
	Send   chan RoundTask
	Recv   chan bool
	SendWG *sync.WaitGroup
	RecvWG *sync.WaitGroup
}

func hasConsensus(values []float64) bool {
	minVal, maxVal := values[0], values[0]
	for _, v := range values[1:] {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal - minVal <= eps
}

func runNode(node *Node, values []float64) {
	for task := range node.Send {
		if task.Stop {
			return
		}

		if task.Partner >= 0 {
			node.Chans[task.Partner] <- node.Value
		}
		node.SendWG.Done()

		<-node.Recv

		if task.Partner >= 0 {
			otherVal := <-node.Chans[node.ID]
			node.Value = (node.Value + otherVal) / 2.0
			values[node.ID] = node.Value
		}
		node.RecvWG.Done()
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		return
	}
	firstLine := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(firstLine[0])
	m, _ := strconv.Atoi(firstLine[1])
	k, _ := strconv.Atoi(firstLine[2])

	if n == 0 {
		return
	}

	if !scanner.Scan() {
		return
	}
	secondLine := strings.Fields(scanner.Text())
	values := make([]float64, n)
	for i := 0; i < n; i++ {
		values[i], _ = strconv.ParseFloat(secondLine[i], 64)
	}

	edges := make([]Edge, 0, m)
	for i := 0; i < m; i++ {
		if !scanner.Scan() {
			return
		}
		line := strings.Fields(scanner.Text())
		u, _ := strconv.Atoi(line[0])
		v, _ := strconv.Atoi(line[1])
		edges = append(edges, Edge{U: u, V: v})
	}

	nodes := make([]Node, n)
	chans := make([]chan float64, n)
	sendChans := make([]chan RoundTask, n)
	recvChan := make(chan bool)
	var sendWG, recvWG sync.WaitGroup

	for i := 0; i < n; i++ {
		chans[i] = make(chan float64, n)
		sendChans[i] = make(chan RoundTask)
	}

	for i := 0; i < n; i++ {
		nodes[i] = Node{
			ID:     i,
			Value:  values[i],
			Chans:  chans,
			Send:   sendChans[i],
			Recv:   recvChan,
			SendWG: &sendWG,
			RecvWG: &recvWG,
		}
		go runNode(&nodes[i], values)
	}

	for iter := 0; iter < k && len(edges) > 0; iter++ {
		edge := edges[rand.Intn(len(edges))]

		sendWG.Add(n)
		for i := 0; i < n; i++ {
			partner := -1
			if i == edge.U {
				partner = edge.V
			} else if i == edge.V {
				partner = edge.U
			}
			sendChans[i] <- RoundTask{Partner: partner}
		}
		sendWG.Wait()

		recvWG.Add(n)
		for i := 0; i < n; i++ {
			recvChan <- true
		}
		recvWG.Wait()
	}

	for i := 0; i < n; i++ {
		sendChans[i] <- RoundTask{Stop: true}
	}

	if hasConsensus(values) {
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		fmt.Printf("Consens: %.4f\n", sum/float64(n))
		return
	}

	for i, v := range values {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("%.4f", v)
	}
	fmt.Println()
}
