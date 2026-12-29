package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

const (
	Citire = iota
	Scriere
	CerereTransfer
	Transfer
	NouPrimar
	Actualizare
	Ack
	Sync
)

type Message struct {
	Tip     int
	Val     int
	X       int
	Id      int
	Raspuns chan int
}

type Comanda struct {
	Tip string
	ID  int
	Val int
}

func citeste() (int, []Comanda, error) {
	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		return 0, nil, fmt.Errorf("lipseste prima linie (n si m)")
	}
	prima := strings.Fields(scanner.Text())
	if len(prima) != 2 {
		return 0, nil, fmt.Errorf("prima linie trebuie sa contina n si m")
	}
	n, err := strconv.Atoi(prima[0])
	if err != nil {
		return 0, nil, err
	}
	m, err := strconv.Atoi(prima[1])
	if err != nil {
		return 0, nil, err
	}
	if n < 1 || m < 0 {
		return 0, nil, fmt.Errorf("n trebuie sa fie cel putin 1, iar m cel putin 0")
	}

	comenzi := make([]Comanda, 0, m)
	for i := 0; i < m; i++ {
		if !scanner.Scan() {
			return 0, nil, fmt.Errorf("lipseste comanda %d", i+1)
		}
		campuri := strings.Fields(scanner.Text())
		if len(campuri) == 0 {
			return 0, nil, fmt.Errorf("comanda %d este goala", i+1)
		}

		switch campuri[0] {
		case "R":
			if len(campuri) != 2 {
				return 0, nil, fmt.Errorf("comanda %d: formatul este R id", i+1)
			}
			id, err := strconv.Atoi(campuri[1])
			if err != nil {
				return 0, nil, err
			}
			if id < 0 || id >= n {
				return 0, nil, fmt.Errorf("comanda %d: id trebuie sa fie intre 0 si %d", i+1, n-1)
			}
			comenzi = append(comenzi, Comanda{"R", id, 0})
		case "W":
			if len(campuri) != 3 {
				return 0, nil, fmt.Errorf("comanda %d: formatul este W id val", i+1)
			}
			id, err := strconv.Atoi(campuri[1])
			if err != nil {
				return 0, nil, err
			}
			val, err := strconv.Atoi(campuri[2])
			if err != nil {
				return 0, nil, err
			}
			if id < 0 || id >= n {
				return 0, nil, fmt.Errorf("comanda %d: id trebuie sa fie intre 0 si %d", i+1, n-1)
			}
			comenzi = append(comenzi, Comanda{"W", id, val})
		case "SYNC":
			if len(campuri) != 1 {
				return 0, nil, fmt.Errorf("comanda %d: formatul este SYNC", i+1)
			}
			comenzi = append(comenzi, Comanda{"SYNC", 0, 0})
		default:
			return 0, nil, fmt.Errorf("comanda %d: comanda necunoscuta %q", i+1, campuri[0])
		}
	}

	return n, comenzi, scanner.Err()
}

func asteaptaConfirmari(inbox chan Message, k int) {
	for k > 0 {
		if (<-inbox).Tip == Ack {
			k--
		}
	}
}

func nod(id, n int, inboxes []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	x := 0
	primar := 0

	for m := range inboxes[id] {
		switch m.Tip {
		case Citire:
			m.Raspuns <- x
		case Scriere:
			if primar == id {
				x = m.Val
				m.Raspuns <- 0
			} else {
				inboxes[primar] <- Message{Tip: CerereTransfer, Val: m.Val, Id: id, Raspuns: m.Raspuns}
			}
		case CerereTransfer:
			primar = m.Id
			inboxes[m.Id] <- Message{Tip: Transfer, Val: m.Val, X: x, Raspuns: m.Raspuns}
		case Transfer:
			primar = id
			x = m.X
			x = m.Val
			for i := 0; i < n; i++ {
				if i != id {
					inboxes[i] <- Message{Tip: NouPrimar, Id: id}
				}
			}
			asteaptaConfirmari(inboxes[id], n-1)
			m.Raspuns <- 0
		case NouPrimar:
			primar = m.Id
			inboxes[m.Id] <- Message{Tip: Ack}
		case Sync:
			if primar != id {
				inboxes[primar] <- m
			} else {
				for i := 0; i < n; i++ {
					if i != id {
						inboxes[i] <- Message{Tip: Actualizare, Val: x, Id: id}
					}
				}
				asteaptaConfirmari(inboxes[id], n-1)
				m.Raspuns <- 0
			}
		case Actualizare:
			x = m.Val
			inboxes[m.Id] <- Message{Tip: Ack}
		}
	}
}

func main() {
	n, comenzi, err := citeste()
	if err != nil {
		fmt.Println("Eroare la citire:", err)
		return
	}

	inboxes := make([]chan Message, n)
	for i := range inboxes {
		inboxes[i] = make(chan Message)
	}

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go nod(i, n, inboxes, &wg)
	}

	raspuns := make(chan int)
	for _, c := range comenzi {
		switch c.Tip {
		case "R":
			inboxes[c.ID] <- Message{Tip: Citire, Raspuns: raspuns}
			fmt.Println(<-raspuns)
		case "W":
			inboxes[c.ID] <- Message{Tip: Scriere, Val: c.Val, Raspuns: raspuns}
			<-raspuns
		case "SYNC":
			inboxes[0] <- Message{Tip: Sync, Raspuns: raspuns}
			<-raspuns
		}
	}

	for _, c := range inboxes {
		close(c)
	}
	wg.Wait()
}
