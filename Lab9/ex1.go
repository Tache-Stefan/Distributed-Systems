package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Op struct {
	Type string // "ins", "del", "noop"
	Pos  int
	Char rune
	ID   int
}

type Message struct {
	Operation string // "INS", "DEL", "READ", "SYNC", "ApplyServer", "Broadcast"
	Op        Op
	SenderID  int
	ReplyTo   chan string
	Exit      bool
}

func applyOp(doc []rune, op Op) []rune {
	switch op.Type {
	case "ins":
		doc = append(doc, 0)
		copy(doc[op.Pos+1:], doc[op.Pos:])
		doc[op.Pos] = op.Char
	case "del":
		doc = append(doc[:op.Pos], doc[op.Pos+1:]...)
	}
	return doc
}

func IT(o1, o2 Op) Op {
	if o1.Type == "noop" || o2.Type == "noop" {
		return o1
	}

	res := o1

	if o1.Type == "ins" && o2.Type == "ins" {
		if o2.Pos < o1.Pos || (o2.Pos == o1.Pos && o2.ID < o1.ID) {
			res.Pos++
		}
	} else if o1.Type == "ins" && o2.Type == "del" {
		if o2.Pos < o1.Pos {
			res.Pos--
		}
	} else if o1.Type == "del" && o2.Type == "ins" {
		if o2.Pos <= o1.Pos {
			res.Pos++
		}
	} else if o1.Type == "del" && o2.Type == "del" {
		if o2.Pos < o1.Pos {
			res.Pos--
		} else if o2.Pos == o1.Pos {
			res.Type = "noop"
		}
	}

	return res
}

func runClient(id int, input chan Message, output chan string, serverChan chan Message, wg *sync.WaitGroup) {
	defer wg.Done()

	var doc []rune
	var buffer []Op

	for message := range input {
		if message.Exit {
			return
		}

		switch message.Operation {
		case "INS":
			op := Op{
				Type: "ins",
				Pos:  message.Op.Pos,
				Char: message.Op.Char,
				ID:   id,
			}
			doc = applyOp(doc, op)
			buffer = append(buffer, op)
			output <- "ok"

		case "DEL":
			op := Op{
				Type: "del",
				Pos:  message.Op.Pos,
				ID:   id,
			}
			doc = applyOp(doc, op)
			buffer = append(buffer, op)
			output <- "ok"

		case "READ":
			output <- string(doc)

		case "SYNC":
			for _, op := range buffer {
				ackChan := make(chan string)
				serverChan <- Message{
					Operation: "ApplyServer",
					Op:        op,
					SenderID:  id,
					ReplyTo:   ackChan,
				}
				<-ackChan
			}
			buffer = nil
			output <- "ok"

		case "Broadcast":
			s := message.Op
			newBuffer := make([]Op, 0, len(buffer))
			for _, l := range buffer {
				newBuffer = append(newBuffer, IT(l, s))
				s = IT(s, l)
			}
			buffer = newBuffer
			doc = applyOp(doc, s)
			message.ReplyTo <- "ok"
		}
	}
}

func runServer(input chan Message, clients []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()

	var doc []rune

	for message := range input {
		if message.Exit {
			return
		}

		if message.Operation == "ApplyServer" {
			doc = applyOp(doc, message.Op)

			ackChan := make(chan string, len(clients))
			for i, client := range clients {
				if i == message.SenderID {
					continue
				}
				client <- Message{
					Operation: "Broadcast",
					Op:        message.Op,
					ReplyTo:   ackChan,
				}
			}

			for i := 0; i < len(clients) - 1; i++ {
				<-ackChan
			}

			message.ReplyTo <- "ok"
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

	clientChans := make([]chan Message, n)
	outputChans := make([]chan string, n)
	serverChan := make(chan Message)
	var wg sync.WaitGroup

	wg.Add(1)
	go runServer(serverChan, clientChans, &wg)

	for i := 0; i < n; i++ {
		clientChans[i] = make(chan Message)
		outputChans[i] = make(chan string)
		wg.Add(1)
		go runClient(i, clientChans[i], outputChans[i], serverChan, &wg)
	}

	for iteration := 0; iteration < m; iteration++ {
		if !scanner.Scan() {
			return
		}

		line := strings.Fields(scanner.Text())
		operation := line[0]

		if operation == "SYNC" {
			for id := 0; id < n; id++ {
				clientChans[id] <- Message{
					Operation: "SYNC",
				}
				<-outputChans[id]
			}
			continue
		}

		idx, _ := strconv.Atoi(line[1])

		switch operation {
		case "INS":
			pos, _ := strconv.Atoi(line[2])
			char := []rune(line[3])[0]
			clientChans[idx] <- Message{
				Operation: "INS",
				Op: Op{
					Pos:  pos,
					Char: char,
				},
			}
			<-outputChans[idx]

		case "DEL":
			pos, _ := strconv.Atoi(line[2])
			clientChans[idx] <- Message{
				Operation: "DEL",
				Op: Op{
					Pos: pos,
				},
			}
			<-outputChans[idx]

		case "READ":
			clientChans[idx] <- Message{
				Operation: "READ",
			}
			val := <-outputChans[idx]
			fmt.Printf("\"%s\"\n", val)
		}
	}

	for i := 0; i < n; i++ {
		clientChans[i] <- Message{
			Exit: true,
		}
	}
	serverChan <- Message{
		Exit: true,
	}

	wg.Wait()
}
