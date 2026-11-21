package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
	"sync"
)

type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Node struct {
	id          int
	x           int
	s           int
	n           int
	isByzantine bool
	inbox       chan Message
}

func majority(node *Node) (int, float64) {
	zeros := 0

	for i := 0; i < node.n; i++ {
		message := <- node.inbox
		if message.Value == 0 {
			zeros++
		}
	}
	ones := node.n - zeros

	if ones > zeros {
		return 1, float64(ones)
	}
	return 0, float64(zeros)
}

func BcastState(node *Node, nodes []Node) {
	for i := 0; i < node.n; i++ {
		nodes[i].inbox <- Message {
			SenderID: node.id,
			Round:    1,
			Value:    node.x,
		}
	}
}

func MaliciousBcastState(node *Node, nodes []Node) {
	for i := 0; i < node.n; i++ {
		nodes[i].inbox <- Message {
			SenderID: node.id,
			Round:    1,
			Value:    rand.Intn(2),
		}
	}
}

func BcastTie(node *Node, nodes []Node, majVal int) {
	for i := 0; i < node.n; i++ {
		nodes[i].inbox <- Message {
			SenderID: node.id,
			Round:    2,
			Value:    majVal,
		}
	}
}

func MaliciousBcastTie(node *Node, nodes []Node, majVal int) {
	for i := 0; i < node.n; i++ {
		nodes[i].inbox <- Message {
			SenderID: node.id,
			Round:    2,
			Value:    rand.Intn(2),
		}
	}
}

func round1(node *Node, nodes []Node, wg *sync.WaitGroup) {
	defer wg.Done()

	if node.isByzantine {
		MaliciousBcastState(node, nodes)
	} else {
		BcastState(node, nodes)
	}
}

func round2(t int, threshold float64, node *Node, nodes []Node, wg *sync.WaitGroup) {
	defer wg.Done()

	maj, mult := majority(node)

	if node.id == t {
		if node.isByzantine {
			MaliciousBcastTie(node, nodes, maj)
		} else {
			BcastTie(node, nodes, maj)
		}
	}

	received := <- node.inbox

	if node.isByzantine {
		node.x = rand.Intn(2)
	} else if mult > threshold {
		node.x = maj
	} else {
		node.x = received.Value
	}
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
	for i := 0; i < n; i++ {
		val, _ := strconv.Atoi(tokensStr[i])
		nodes[i] = Node{
			id:          i,
			x:           val,
			s:           s,
			n:           n,
			isByzantine: false,
			inbox:       make(chan Message, n + 1),
		}
	}

	perm := rand.Perm(n)
	for i := 0; i < s; i++ {
		nodes[perm[i]].isByzantine = true
	}

	threshold := float64(n) / 2.0 + float64(s)
	var wg sync.WaitGroup

	for t := 0; t <= s + 1; t++ {
		for i := 0; i < n; i++ {
			wg.Add(1)
			go round1(&nodes[i], nodes, &wg)
		}
		wg.Wait()

		for i := 0; i < n; i++ {
			wg.Add(1)
			go round2(t, threshold, &nodes[i], nodes, &wg)
		}
		wg.Wait()
	}

	consensus := -1
	for i := 0; i < n; i++ {
		if nodes[i].isByzantine {
			continue
		}
		consensus = nodes[i].x
		break
	}

	fmt.Printf("Consensus is: %d\n", consensus)
}
