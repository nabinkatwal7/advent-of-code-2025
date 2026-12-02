package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// Part1 classifies each region with two cheap bounds:
//   - too many present cells for the area            -> cannot fit
//   - every present fits in its own 3x3 block, and
//     enough 3x3 blocks exist                        -> can fit
//
// Anything in between would need a real packing search; it is counted separately.
func Part1() {
	data, err := os.ReadFile("cmd/input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var cells []int
	fit, undecided := 0, 0
	for _, sec := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n\n") {
		lines := strings.Split(strings.TrimSpace(sec), "\n")
		if !strings.Contains(lines[0], "x") {
			cells = append(cells, strings.Count(sec, "#"))
			continue
		}
		for _, l := range lines {
			var w, h int
			dims, rest, _ := strings.Cut(l, ":")
			fmt.Sscanf(dims, "%dx%d", &w, &h)
			need, count := 0, 0
			for i, f := range strings.Fields(rest) {
				var n int
				fmt.Sscanf(f, "%d", &n)
				need += n * cells[i]
				count += n
			}
			switch {
			case need > w*h:
			case count <= (w/3)*(h/3):
				fit++
			default:
				undecided++
			}
		}
	}
	fmt.Println("Part 1:", fit, "(undecided:", undecided, ")")
}
