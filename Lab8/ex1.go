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
	ReplyTo   chan int
	Exit      bool
}

func runNode(value int, input chan Message, output chan int, mainOutput chan Message, wg *sync.WaitGroup) {
	defer wg.Done()

	for message := range input {
		if message.Exit {
			return
		}
		
		switch message.Operation {
		case "R":
			output <- value

		case "W":
			go func(val int) {
				ackChan := make(chan int)
				mainOutput <- Message{
					Value:     val,
					Operation: "W",
					ReplyTo:   ackChan,
				}
				<-ackChan
				output <- 1
			}(message.Value)

		case "Update":
			value = message.Value
			message.ReplyTo <- 1
		}
	}
}

func runMainNode(value int, input chan Message, output chan int, nodes []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()

	for message := range input {
		if message.Exit {
			return
		}
		
		switch message.Operation {
		case "R":
			output <- value

		case "W":
			value = message.Value

			ackChan := make(chan int, len(nodes))
			for i, node := range nodes {
				if i == 0 {
					continue
				}
				node <- Message{
					Value:     message.Value,
					Operation: "Update",
					ReplyTo:   ackChan,
				}
			}

			for i := 1; i < len(nodes); i++ {
				<-ackChan
			}

			if message.ReplyTo != nil {
				message.ReplyTo <- 1
			} else {
				output <- 1
			}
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

	inputChans  := make([]chan Message, n)
	outputChans := make([]chan int, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		inputChans[i]  = make(chan Message)
		outputChans[i] = make(chan int)
		wg.Add(1)
		if i == 0 {
			go runMainNode(0, inputChans[i], outputChans[i], inputChans, &wg)
			continue
		}
		go runNode(0, inputChans[i], outputChans[i], inputChans[0], &wg)
	}

	for iteration := 0; iteration < m; iteration++ {
		if !scanner.Scan() {
			return
		}

		line := strings.Fields(scanner.Text())
		operation := line[0]

		idx, _ := strconv.Atoi(line[1])
		value := 0

		if operation == "W" {
			value, _ = strconv.Atoi(line[2])
		}

		inputChans[idx] <- Message {
			Value:     value,
			Operation: operation,
			Exit:      false,
		}

		if operation == "R" {
			value = <-outputChans[idx]
			fmt.Println(value)
		} else if operation == "W" {
			<-outputChans[idx]
		}
	}

	for i := 0; i < n; i++ {
		inputChans[i] <- Message {
			Exit:      true,
		}
	}

	wg.Wait()
}
