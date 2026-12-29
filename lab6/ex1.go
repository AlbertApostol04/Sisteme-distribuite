package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
)

func diametru(adj [][]int) int {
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

func numere(linie string) ([]int, error) {
	campuri := strings.Fields(linie)
	rezultat := make([]int, 0, len(campuri))
	for _, c := range campuri {
		v, err := strconv.Atoi(c)
		if err != nil {
			return nil, err
		}
		rezultat = append(rezultat, v)
	}
	return rezultat, nil
}

func citeste() (int, int, []int, [][]int, error) {
	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		return 0, 0, nil, nil, fmt.Errorf("lipseste prima linie (n si s)")
	}
	prima, err := numere(scanner.Text())
	if err != nil {
		return 0, 0, nil, nil, err
	}
	if len(prima) != 2 {
		return 0, 0, nil, nil, fmt.Errorf("prima linie trebuie sa contina n si s")
	}
	n, s := prima[0], prima[1]
	if n < 1 {
		return 0, 0, nil, nil, fmt.Errorf("n trebuie sa fie cel putin 1")
	}
	if s < 0 || s >= n {
		return 0, 0, nil, nil, fmt.Errorf("s trebuie sa fie intre 0 si n-1")
	}

	if !scanner.Scan() {
		return 0, 0, nil, nil, fmt.Errorf("lipseste linia cu token-uri")
	}
	tokeni, err := numere(scanner.Text())
	if err != nil {
		return 0, 0, nil, nil, err
	}
	if len(tokeni) != n {
		return 0, 0, nil, nil, fmt.Errorf("trebuie sa fie %d token-uri, nu %d", n, len(tokeni))
	}

	adj := make([][]int, n)
	for i := 0; i < n; i++ {
		if !scanner.Scan() {
			return 0, 0, nil, nil, fmt.Errorf("lipseste lista de adiacenta a nodului %d", i)
		}
		vecini, err := numere(scanner.Text())
		if err != nil {
			return 0, 0, nil, nil, err
		}
		for _, v := range vecini {
			if v < 0 || v >= n {
				return 0, 0, nil, nil, fmt.Errorf("nodul %d are vecinul %d, in afara intervalului 0..%d", i, v, n-1)
			}
		}
		adj[i] = vecini
	}

	return n, s, tokeni, adj, scanner.Err()
}

func egale(a, b Memory) bool {
	if len(a) != len(b) {
		return false
	}
	for info := range a {
		if _, ok := b[info]; !ok {
			return false
		}
	}
	return true
}

func main() {
	n, s, tokeni, adj, err := citeste()
	if err != nil {
		fmt.Println("Eroare la citire:", err)
		return
	}

	diam := diametru(adj)
	if diam == -1 {
		fmt.Println("Graful nu este tare conex")
		return
	}

	noduri := make([]Node, n)
	for i := 0; i < n; i++ {
		noduri[i] = Node{ID: i, Neighbors: adj[i], M: Memory{Info{i, tokeni[i]}: {}}}
	}

	cazute := []int{}
	t := 0
	for {
		primit := make([]Memory, n)
		for i := range primit {
			primit[i] = Memory{}
		}

		for i := range noduri {
			if noduri[i].Crashed {
				continue
			}
			for _, j := range noduri[i].Neighbors {
				if noduri[j].Crashed {
					continue
				}
				for info := range noduri[i].M {
					primit[j][info] = struct{}{}
				}
			}
		}

		for i := range noduri {
			if noduri[i].Crashed {
				continue
			}
			for info := range primit[i] {
				noduri[i].M[info] = struct{}{}
			}
		}

		if t > (s+1)*diam {
			break
		}

		if len(cazute) < s && rand.Intn(3) == 0 {
			vii := []int{}
			for i := range noduri {
				if !noduri[i].Crashed {
					vii = append(vii, i)
				}
			}
			ales := vii[rand.Intn(len(vii))]
			noduri[ales].Crashed = true
			cazute = append(cazute, ales)
		}

		t++
	}

	corect := -1
	for i := range noduri {
		if noduri[i].Crashed {
			continue
		}
		if corect == -1 {
			corect = i
		} else if !egale(noduri[corect].M, noduri[i].M) {
			fmt.Println("EROARE: nodurile corecte nu au aceeasi memorie (s trebuie sa fie mai mic decat conectivitatea grafului)")
			return
		}
	}

	rezultat := make([]Info, 0, len(noduri[corect].M))
	for info := range noduri[corect].M {
		rezultat = append(rezultat, info)
	}
	sort.Slice(rezultat, func(a, b int) bool { return rezultat[a].ID < rezultat[b].ID })

	fmt.Fprintln(os.Stderr, "Noduri cazute:", cazute)
	fmt.Println("Diametru:", diam)
	fmt.Println("Iteratia de oprire:", t)
	for k, info := range rezultat {
		if k > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("(%d, %d)", info.ID, info.Value)
	}
	fmt.Println()
}
