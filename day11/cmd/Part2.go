package cmd

import "fmt"

func Part2() {
	g := load()
	a := paths(g, "svr", "fft") * paths(g, "fft", "dac") * paths(g, "dac", "out")
	b := paths(g, "svr", "dac") * paths(g, "dac", "fft") * paths(g, "fft", "out")
	fmt.Println("Part 2:", a+b)
}
