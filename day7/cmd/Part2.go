package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func Part2() {
	data, err := os.ReadFile("cmd/input/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	var grid []string
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			grid = append(grid, l)
		}
	}

	// timelines[c] = number of timelines whose particle is currently in column c
	timelines := map[int]int64{}
	for c, ch := range grid[0] {
		if ch == 'S' {
			timelines[c] = 1
		}
	}

	for _, row := range grid[1:] {
		next := map[int]int64{}
		for c, n := range timelines {
			if row[c] == '^' {
				if c > 0 {
					next[c-1] += n
				}
				if c < len(row)-1 {
					next[c+1] += n
				}
			} else {
				next[c] += n
			}
		}
		timelines = next
	}

	var total int64
	for _, n := range timelines {
		total += n
	}
	fmt.Println("Part 2:", total)
}
