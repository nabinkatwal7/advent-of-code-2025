package cmd

import (
	"fmt"
	"log"
	"math/bits"
	"os"
	"strconv"
	"strings"
)

type machine struct {
	target  uint
	buttons [][]int
	joltage []int
}

func load() []machine {
	data, err := os.ReadFile("cmd/input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var ms []machine
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		var m machine
		lb, rb := strings.Index(l, "["), strings.Index(l, "]")
		for i, c := range l[lb+1 : rb] {
			if c == '#' {
				m.target |= 1 << uint(i)
			}
		}
		rest := l[rb+1:]
		cb := strings.Index(rest, "{")
		for _, f := range strings.Fields(rest[:cb]) {
			var b []int
			for _, s := range strings.Split(strings.Trim(f, "()"), ",") {
				v, _ := strconv.Atoi(s)
				b = append(b, v)
			}
			m.buttons = append(m.buttons, b)
		}
		for _, s := range strings.Split(strings.Trim(strings.TrimSpace(rest[cb:]), "{}"), ",") {
			v, _ := strconv.Atoi(s)
			m.joltage = append(m.joltage, v)
		}
		ms = append(ms, m)
	}
	return ms
}

func Part1() {
	total := 0
	for _, m := range load() {
		masks := make([]uint, len(m.buttons))
		for i, b := range m.buttons {
			for _, x := range b {
				masks[i] |= 1 << uint(x)
			}
		}
		best := -1
		for s := 0; s < 1<<uint(len(masks)); s++ {
			var x uint
			for i := range masks {
				if s>>uint(i)&1 == 1 {
					x ^= masks[i]
				}
			}
			if x == m.target {
				if c := bits.OnesCount(uint(s)); best < 0 || c < best {
					best = c
				}
			}
		}
		total += best
	}
	fmt.Println("Part 1:", total)
}
