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

type Node struct {
	ID        int
	Infected  bool
	Neighbors []int
	Chans     []chan bool
	Send      chan bool
	Recv      chan bool
	SendWG    *sync.WaitGroup
	RecvWG    *sync.WaitGroup
}

func allInfected(infected []bool) bool {
	for _, v := range infected {
		if !v {
			return false
		}
	}
	return true
}

func runNode(node *Node, infected []bool, messagesSentChan chan int) {
	messagesSent := 0

	for <-node.Send {
		if node.Infected && len(node.Neighbors) > 0 {
			randomNeigh := node.Neighbors[rand.Intn(len(node.Neighbors))]
			node.Chans[randomNeigh] <- true
			messagesSent++
		}
		node.SendWG.Done()

		<-node.Recv

		for count := len(node.Chans[node.ID]); count > 0; count-- {
			if <-node.Chans[node.ID] {
				node.Infected = true
				infected[node.ID] = true
			}
		}
		node.RecvWG.Done()
	}

	messagesSentChan <- messagesSent
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		return
	}

	firstLine := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(firstLine[0])
	m, _ := strconv.Atoi(firstLine[1])
	s, _ := strconv.Atoi(firstLine[2])

	nodes := make([]Node, n)
	adj := make([][]int, n)
	chans := make([]chan bool, n)

	for i := 0; i < n; i++ {
		chans[i] = make(chan bool, n)
	}

	for i := 0; i < m; i++ {
		if !scanner.Scan() {
			return
		}

		line := strings.Fields(scanner.Text())
		u, _ := strconv.Atoi(line[0])
		v, _ := strconv.Atoi(line[1])

		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	sendChan := make(chan bool)
	recvChan := make(chan bool)
	var sendWG, recvWG sync.WaitGroup

	infected := make([]bool, n)
	infected[s] = true

	for i := 0; i < n; i++ {
		nodes[i] = Node{
			ID:        i,
			Infected:  i == s,
			Neighbors: adj[i],
			Chans:     chans,
			Send:      sendChan,
			Recv:      recvChan,
			SendWG:    &sendWG,
			RecvWG:    &recvWG,
		}
	}

	messagesSentChans := make([]chan int, n)
	for i := 0; i < n; i++ {
		messagesSentChans[i] = make(chan int, 1)
		go runNode(&nodes[i], infected, messagesSentChans[i])
	}

	rounds := 0
	for !allInfected(infected) {
		rounds++

		sendWG.Add(n)
		for i := 0; i < n; i++ {
			sendChan <- true
		}
		sendWG.Wait()

		recvWG.Add(n)
		for i := 0; i < n; i++ {
			recvChan <- true
		}
		recvWG.Wait()
	}

	for i := 0; i < n; i++ {
		sendChan <- false
	}

	messagesSent := 0
	for i := 0; i < n; i++ {
		messagesSent += <-messagesSentChans[i]
	}

	fmt.Printf("%d\n", rounds)
	fmt.Printf("%d\n", messagesSent)
}
