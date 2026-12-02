package cmd

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

type pair struct {
	a, b int
	d    int64
}

func find(p []int, x int) int {
	for p[x] != x {
		p[x] = p[p[x]]
		x = p[x]
	}
	return x
}

func load() [][3]int64 {
	data, err := os.ReadFile("cmd/input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var pts [][3]int64
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		var p [3]int64
		fmt.Sscanf(l, "%d,%d,%d", &p[0], &p[1], &p[2])
		pts = append(pts, p)
	}
	return pts
}

func sortedPairs(pts [][3]int64) []pair {
	var ps []pair
	for i := range pts {
		for j := i + 1; j < len(pts); j++ {
			var d int64
			for k := 0; k < 3; k++ {
				x := pts[i][k] - pts[j][k]
				d += x * x
			}
			ps = append(ps, pair{i, j, d})
		}
	}
	sort.Slice(ps, func(x, y int) bool { return ps[x].d < ps[y].d })
	return ps
}

func Part1() {
	pts := load()
	n := 1000
	if len(pts) == 20 {
		n = 10
	}
	parent := make([]int, len(pts))
	size := make([]int64, len(pts))
	for i := range parent {
		parent[i], size[i] = i, 1
	}
	for _, p := range sortedPairs(pts)[:n] {
		a, b := find(parent, p.a), find(parent, p.b)
		if a != b {
			parent[a] = b
			size[b] += size[a]
		}
	}
	var sizes []int64
	for i := range parent {
		if find(parent, i) == i {
			sizes = append(sizes, size[i])
		}
	}
	sort.Slice(sizes, func(x, y int) bool { return sizes[x] > sizes[y] })
	fmt.Println("Part 1:", sizes[0]*sizes[1]*sizes[2])
}
