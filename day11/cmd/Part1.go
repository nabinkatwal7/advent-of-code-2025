package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func load() map[string][]string {
	data, err := os.ReadFile("cmd/input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	g := map[string][]string{}
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		name, outs, _ := strings.Cut(l, ":")
		g[name] = strings.Fields(outs)
	}
	return g
}

// paths counts the paths from src to dst in the DAG.
func paths(g map[string][]string, src, dst string) int64 {
	memo := map[string]int64{}
	var f func(n string) int64
	f = func(n string) int64 {
		if n == dst {
			return 1
		}
		if v, ok := memo[n]; ok {
			return v
		}
		var t int64
		for _, o := range g[n] {
			t += f(o)
		}
		memo[n] = t
		return t
	}
	return f(src)
}

func Part1() {
	fmt.Println("Part 1:", paths(load(), "you", "out"))
}
