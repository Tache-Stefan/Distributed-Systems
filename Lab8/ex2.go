package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Message struct {
	Value     int
	Operation string
	SenderID  int
	ReplyTo   chan int
	Exit      bool
}

func runNode(id int, nodes []chan Message, output chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	value := 0
	primaryID := 0

	for message := range nodes[id] {
		if message.Exit {
			return
		}

		switch message.Operation {
		case "R":
			output <- value

		case "W":
			if primaryID != id {
				transferAck := make(chan int)
				nodes[primaryID] <- Message{
					Operation: "TransferReq",
					SenderID:  id,
					ReplyTo:   transferAck,
				}
				value = <-transferAck

				primaryID = id
				infoAck := make(chan int, len(nodes))
				for i, node := range nodes {
					if i == id {
						continue
					}
					node <- Message{
						Value:     id,
						Operation: "NewPrimary",
						ReplyTo:   infoAck,
					}
				}
				for i := 1; i < len(nodes); i++ {
					<-infoAck
				}
			}

			value = message.Value
			output <- 1

		case "TransferReq":
			primaryID = message.SenderID
			message.ReplyTo <- value

		case "NewPrimary":
			primaryID = message.Value
			message.ReplyTo <- 1

		case "SYNC":
			ackChan := make(chan int, len(nodes))
			for i, node := range nodes {
				if i == id {
					continue
				}
				node <- Message{
					Value:     value,
					Operation: "Update",
					ReplyTo:   ackChan,
				}
			}

			for i := 1; i < len(nodes); i++ {
				<-ackChan
			}
			output <- 1

		case "Update":
			value = message.Value
			message.ReplyTo <- 1
		}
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

	inputChans := make([]chan Message, n)
	outputChans := make([]chan int, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		inputChans[i] = make(chan Message)
		outputChans[i] = make(chan int)
	}

	for i := 0; i < n; i++ {
		wg.Add(1)
		go runNode(i, inputChans, outputChans[i], &wg)
	}

	currentPrimary := 0

	for iteration := 0; iteration < m; iteration++ {
		if !scanner.Scan() {
			return
		}

		line := strings.Fields(scanner.Text())
		operation := line[0]

		if operation == "SYNC" {
			inputChans[currentPrimary] <- Message{
				Operation: "SYNC",
			}
			<-outputChans[currentPrimary]
			continue
		}

		idx, _ := strconv.Atoi(line[1])
		value := 0

		if operation == "W" {
			value, _ = strconv.Atoi(line[2])
		}

		inputChans[idx] <- Message{
			Value:     value,
			Operation: operation,
		}

		if operation == "R" {
			value = <-outputChans[idx]
			fmt.Println(value)
		} else if operation == "W" {
			<-outputChans[idx]
			currentPrimary = idx
		}
	}

	for i := 0; i < n; i++ {
		inputChans[i] <- Message{
			Exit: true,
		}
	}

	wg.Wait()
}
