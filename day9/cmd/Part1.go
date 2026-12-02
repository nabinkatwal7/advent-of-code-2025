package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func load() [][2]int64 {
	data, err := os.ReadFile("cmd/input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var pts [][2]int64
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		var p [2]int64
		fmt.Sscanf(l, "%d,%d", &p[0], &p[1])
		pts = append(pts, p)
	}
	return pts
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func Part1() {
	pts := load()
	var best int64
	for i := range pts {
		for j := i + 1; j < len(pts); j++ {
			a := (abs(pts[i][0]-pts[j][0]) + 1) * (abs(pts[i][1]-pts[j][1]) + 1)
			if a > best {
				best = a
			}
		}
	}
	fmt.Println("Part 1:", best)
}
