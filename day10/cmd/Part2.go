package cmd

import (
	"fmt"
	"math"
)

type pattern struct {
	cost int
	eff  []int
}

// Part2 uses the parity-halving trick: the presses of every button split into
// a 0/1 pattern (which fixes the parity of each counter) plus pairs of presses.
// f(b) = min over patterns p matching b's parity of |p| + 2*f((b-eff(p))/2).
func Part2() {
	total := 0
	for _, m := range load() {
		n := len(m.joltage)
		byParity := map[uint][]pattern{}
		for s := 0; s < 1<<uint(len(m.buttons)); s++ {
			eff := make([]int, n)
			cost := 0
			for i, b := range m.buttons {
				if s>>uint(i)&1 == 1 {
					cost++
					for _, x := range b {
						eff[x]++
					}
				}
			}
			var par uint
			for i, v := range eff {
				par |= uint(v&1) << uint(i)
			}
			byParity[par] = append(byParity[par], pattern{cost, eff})
		}
		memo := map[string]int{}
		var f func(b []int) int
		f = func(b []int) int {
			zero := true
			var par uint
			for i, v := range b {
				if v != 0 {
					zero = false
				}
				par |= uint(v&1) << uint(i)
			}
			if zero {
				return 0
			}
			key := fmt.Sprint(b)
			if v, ok := memo[key]; ok {
				return v
			}
			best := math.MaxInt32
			for _, p := range byParity[par] {
				nb := make([]int, n)
				ok := true
				for i := range b {
					d := b[i] - p.eff[i]
					if d < 0 {
						ok = false
						break
					}
					nb[i] = d / 2
				}
				if !ok {
					continue
				}
				if r := f(nb); r != math.MaxInt32 && p.cost+2*r < best {
					best = p.cost + 2*r
				}
			}
			memo[key] = best
			return best
		}
		total += f(m.joltage)
	}
	fmt.Println("Part 2:", total)
}
