package cmd

import "fmt"

func Part2() {
	pts := load()
	parent := make([]int, len(pts))
	for i := range parent {
		parent[i] = i
	}
	comps := len(pts)
	for _, p := range sortedPairs(pts) {
		a, b := find(parent, p.a), find(parent, p.b)
		if a != b {
			parent[a] = b
			if comps--; comps == 1 {
				fmt.Println("Part 2:", pts[p.a][0]*pts[p.b][0])
				return
			}
		}
	}
}
