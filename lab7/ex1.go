package main

import (
	"fmt"
	"math/rand"
	"os"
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

type barrier struct {
	mu    sync.Mutex
	cond  *sync.Cond
	total int
	count int
	gen   int
}

func newBarrier(total int) *barrier {
	b := &barrier{total: total}
	b.cond = sync.NewCond(&b.mu)
	return b
}

func (b *barrier) wait() {
	b.mu.Lock()
	defer b.mu.Unlock()
	g := b.gen
	b.count++
	if b.count == b.total {
		b.count = 0
		b.gen++
		b.cond.Broadcast()
		return
	}
	for g == b.gen {
		b.cond.Wait()
	}
}

func Maj(U []int, n int) (value, mult int) {
	ones := 0
	for _, v := range U {
		ones += v
	}
	if ones >= n/2+1 {
		return 1, ones
	}
	return 0, len(U) - ones
}

func BcastState(nodes []*Node, from *Node) {
	for _, to := range nodes {
		to.inbox <- Message{SenderID: from.id, Round: 1, Value: from.x}
	}
}

func MaliciousBcastState(nodes []*Node, from *Node) {
	for _, to := range nodes {
		v := rand.Intn(2)
		to.inbox <- Message{SenderID: from.id, Round: 1, Value: v}
	}
}

func BcastTie(nodes []*Node, from *Node, majority int) {
	for _, to := range nodes {
		if to.id != from.id {
			to.inbox <- Message{SenderID: from.id, Round: 2, Value: majority}
		}
	}
}

func MaliciousBcastTie(nodes []*Node, from *Node) {
	for _, to := range nodes {
		if to.id != from.id {
			to.inbox <- Message{SenderID: from.id, Round: 2, Value: rand.Intn(2)}
		}
	}
}

func run(me *Node, nodes []*Node, bar *barrier, wg *sync.WaitGroup) {
	defer wg.Done()
	n, s := me.n, me.s

	for t := 0; t <= s+1; t++ {

		if me.isByzantine {
			MaliciousBcastState(nodes, me)
		} else {
			BcastState(nodes, me)
		}
		U := make([]int, 0, n)
		for k := 0; k < n; k++ {
			U = append(U, (<-me.inbox).Value)
		}
		majority, mult := Maj(U, n)

		king := t % n
		tie := majority
		if me.id == king {
			if me.isByzantine {
				MaliciousBcastTie(nodes, me)
			} else {
				BcastTie(nodes, me, majority)
			}
		} else {
			tie = (<-me.inbox).Value
		}

		if 2*mult > n+2*s {
			me.x = majority
		} else {
			me.x = tie
		}

		bar.wait()
	}
}

func main() {
	var n, s int
	if _, err := fmt.Scan(&n, &s); err != nil {
		fmt.Println("Eroare la citire: ", err)
		return
	}
	if n < 1 || s < 0 || n <= 4*s {
		fmt.Println("Trebuie sa fie n > 4s")
		return
	}

	init := make([]int, n)
	for i := range init {
		if _, err := fmt.Scan(&init[i]); err != nil || (init[i] != 0 && init[i] != 1) {
			fmt.Println("Valorile initiale trebuie sa fie 0 sau 1")
			return
		}
	}

	worst, verbose := false, false
	for _, a := range os.Args[1:] {
		switch a {
		case "-worst":
			worst = true
		case "-v":
			verbose = true
		}
	}

	order := rand.Perm(n)
	if worst {
		for i := range order {
			order[i] = i
		}
	}
	byz := make([]bool, n)
	for _, id := range order[:s] {
		byz[id] = true
	}

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{id: i, x: init[i], s: s, n: n, isByzantine: byz[i], inbox: make(chan Message, n+1)}
	}

	bar := newBarrier(n)
	var wg sync.WaitGroup
	for _, nd := range nodes {
		wg.Add(1)
		go run(nd, nodes, bar, &wg)
	}
	wg.Wait()

	final := -1
	for _, nd := range nodes {
		if nd.isByzantine {
			continue
		}
		if final == -1 {
			final = nd.x
		} else if nd.x != final {
			fmt.Println("EROARE:nodurile corecte nu au ajuns la consens")
			return
		}
	}

	if verbose {
		fmt.Fprintln(os.Stderr, "bizantine:", byz)
		for _, nd := range nodes {
			fmt.Fprintf(os.Stderr, "nod %d (bizantin=%v): %d\n", nd.id, nd.isByzantine, nd.x)
		}
	}
	fmt.Println(final)
}
