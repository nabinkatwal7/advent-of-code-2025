package cmd

import (
	"fmt"
	"sort"
)

func uniq(v []int64) []int64 {
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	out := v[:0]
	for i, x := range v {
		if i == 0 || x != v[i-1] {
			out = append(out, x)
		}
	}
	return out
}

func Part2() {
	pts := load()
	var xs, ys []int64
	for _, p := range pts {
		xs = append(xs, p[0])
		ys = append(ys, p[1])
	}
	xs, ys = uniq(xs), uniq(ys)
	xi := map[int64]int{}
	yi := map[int64]int{}
	for i, x := range xs {
		xi[x] = i
	}
	for i, y := range ys {
		yi[y] = i
	}
	// compressed grid: index 2*i+1 is a coordinate, even indices are gaps; 1 cell of padding each side
	W, H := 2*len(xs)+1, 2*len(ys)+1
	g := make([][]byte, H) // 0 unknown, 1 boundary, 2 outside
	for i := range g {
		g[i] = make([]byte, W)
	}
	n := len(pts)
	for i := 0; i < n; i++ {
		a, b := pts[i], pts[(i+1)%n]
		x1, y1, x2, y2 := 2*xi[a[0]]+1, 2*yi[a[1]]+1, 2*xi[b[0]]+1, 2*yi[b[1]]+1
		if x1 > x2 {
			x1, x2 = x2, x1
		}
		if y1 > y2 {
			y1, y2 = y2, y1
		}
		for y := y1; y <= y2; y++ {
			for x := x1; x <= x2; x++ {
				g[y][x] = 1
			}
		}
	}
	stack := [][2]int{{0, 0}}
	g[0][0] = 2
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y := c[0]+d[0], c[1]+d[1]
			if x >= 0 && y >= 0 && x < W && y < H && g[y][x] == 0 {
				g[y][x] = 2
				stack = append(stack, [2]int{x, y})
			}
		}
	}
	// prefix sums of outside cells
	ps := make([][]int, H+1)
	for i := range ps {
		ps[i] = make([]int, W+1)
	}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			v := 0
			if g[y][x] == 2 {
				v = 1
			}
			ps[y+1][x+1] = v + ps[y][x+1] + ps[y+1][x] - ps[y][x]
		}
	}
	var best int64
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			a, b := pts[i], pts[j]
			area := (abs(a[0]-b[0]) + 1) * (abs(a[1]-b[1]) + 1)
			if area <= best {
				continue
			}
			x1, x2 := 2*xi[a[0]]+1, 2*xi[b[0]]+1
			y1, y2 := 2*yi[a[1]]+1, 2*yi[b[1]]+1
			if x1 > x2 {
				x1, x2 = x2, x1
			}
			if y1 > y2 {
				y1, y2 = y2, y1
			}
			if ps[y2+1][x2+1]-ps[y1][x2+1]-ps[y2+1][x1]+ps[y1][x1] == 0 {
				best = area
			}
		}
	}
	fmt.Println("Part 2:", best)
}
