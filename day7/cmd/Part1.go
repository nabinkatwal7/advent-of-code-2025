package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func Part1() {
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

	// beams holds the columns that currently have a beam
	beams := map[int]bool{}
	for c, ch := range grid[0] {
		if ch == 'S' {
			beams[c] = true
		}
	}

	splits := 0
	for _, row := range grid[1:] {
		next := map[int]bool{}
		for c := range beams {
			if row[c] == '^' {
				splits++
				if c > 0 {
					next[c-1] = true
				}
				if c < len(row)-1 {
					next[c+1] = true
				}
			} else {
				next[c] = true
			}
		}
		beams = next
	}

	fmt.Println("Part 1:", splits)
}
