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
	Redirectionare
	Actualizare
	Ack
	Gata
)

type Message struct {
	Tip       int
	Val       int
	Initiator int
	Raspuns   chan int
}

type Operatie struct {
	Tip string
	ID  int
	Val int
}

func citeste() (int, []Operatie, error) {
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

	operatii := make([]Operatie, 0, m)
	for i := 0; i < m; i++ {
		if !scanner.Scan() {
			return 0, nil, fmt.Errorf("lipseste operatia %d", i+1)
		}
		campuri := strings.Fields(scanner.Text())
		if len(campuri) == 0 {
			return 0, nil, fmt.Errorf("operatia %d este goala", i+1)
		}

		switch campuri[0] {
		case "R":
			if len(campuri) != 2 {
				return 0, nil, fmt.Errorf("operatia %d: formatul este R id", i+1)
			}
			id, err := strconv.Atoi(campuri[1])
			if err != nil {
				return 0, nil, err
			}
			if id < 0 || id >= n {
				return 0, nil, fmt.Errorf("operatia %d: id trebuie sa fie intre 0 si %d", i+1, n-1)
			}
			operatii = append(operatii, Operatie{"R", id, 0})
		case "W":
			if len(campuri) != 3 {
				return 0, nil, fmt.Errorf("operatia %d: formatul este W id val", i+1)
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
				return 0, nil, fmt.Errorf("operatia %d: id trebuie sa fie intre 0 si %d", i+1, n-1)
			}
			operatii = append(operatii, Operatie{"W", id, val})
		default:
			return 0, nil, fmt.Errorf("operatia %d: comanda necunoscuta %q", i+1, campuri[0])
		}
	}

	return n, operatii, scanner.Err()
}

func scrieLaPrimar(n int, inboxes []chan Message, val, initiator int, raspuns chan int) int {
	for i := 1; i < n; i++ {
		inboxes[i] <- Message{Tip: Actualizare, Val: val}
	}

	confirmari := 0
	for confirmari < n-1 {
		if (<-inboxes[0]).Tip == Ack {
			confirmari++
		}
	}

	if initiator == 0 {
		raspuns <- 0
	} else {
		inboxes[initiator] <- Message{Tip: Gata, Raspuns: raspuns}
	}
	return val
}

func nod(id, n int, inboxes []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	x := 0

	for m := range inboxes[id] {
		switch m.Tip {
		case Citire:
			m.Raspuns <- x
		case Scriere:
			if id == 0 {
				x = scrieLaPrimar(n, inboxes, m.Val, 0, m.Raspuns)
			} else {
				inboxes[0] <- Message{Tip: Redirectionare, Val: m.Val, Initiator: id, Raspuns: m.Raspuns}
			}
		case Redirectionare:
			x = scrieLaPrimar(n, inboxes, m.Val, m.Initiator, m.Raspuns)
		case Actualizare:
			x = m.Val
			inboxes[0] <- Message{Tip: Ack}
		case Gata:
			m.Raspuns <- 0
		}
	}
}

func main() {
	n, operatii, err := citeste()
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
	for _, op := range operatii {
		if op.Tip == "R" {
			inboxes[op.ID] <- Message{Tip: Citire, Raspuns: raspuns}
			fmt.Println(<-raspuns)
		} else {
			inboxes[op.ID] <- Message{Tip: Scriere, Val: op.Val, Raspuns: raspuns}
			<-raspuns
		}
	}

	for _, c := range inboxes {
		close(c)
	}
	wg.Wait()
}
