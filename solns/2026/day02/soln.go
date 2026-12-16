package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	input := strings.ReplaceAll(string(data), "\r\n", "\n")
	var lines []string
	if input != "" {
		lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	}

	fmt.Println("Part 1:", soln1(lines))
	fmt.Println("Part 2:", soln2(lines))
}

// robot pattern: roygbv
// at start of program, robot starts at "r"
// use modulo and index math to stay within boundaries and get distance
// robot travels at least 1 and at most 6, or basically len(pattern)
// robot travels with modulo until wp == curr
var pattern = "roygbv"

func computeTotalDist(program string) int {
	patternRunes := []rune(pattern)
	total, curr, n := 0, patternRunes[0], len(pattern)
	// ill come up with a math way later (prob is possible idk)
	for _, wp := range program {
		dst := 0
		// travel at most n times to get next wp, then calc dist. if we found the wp early, stop
		start := strings.IndexRune(pattern, curr)
		if curr == wp {
			dst = n
			curr = wp
		} else {
			idx := start
			for i := range n {
				if patternRunes[idx] == wp {
					break
				}
				idx = (i + start + 1) % n
				dst += 1
			}
			curr = patternRunes[idx]
		}
		total += dst
	}
	return total
}

func soln1(lines []string) int {
	line := lines[0] // only 1 line to be expected
	return computeTotalDist(line)
}

type Waypoint struct {
	Character rune
	Distance  int
}

func soln2(lines []string) int {
	line, patternRunes, n, total := lines[0], []rune(pattern), len(pattern), 0
	// build counter of program, iterate len(program),
	// get position of curr in pattern, calculate dist between each character (remember, using pattern),
	// then decrement counter each time
	counter := make(map[rune]int)
	for _, ch := range line {
		counter[ch]++
	}
	curr := patternRunes[0]
	for range len(line) {
		// robot pattern: roygbv
		// only add wps that exist in program or counter
		matched := make(map[rune]struct{})
		for _, r := range patternRunes {
			if _, ok := counter[r]; ok {
				matched[r] = struct{}{}
			}
		}
		// then get dist for each one
		currCharMaxDist := Waypoint{Character: 0, Distance: 0}
		start := strings.IndexRune(pattern, curr)
		for m := range matched {
			idx := start
			dst := 0
			if m == curr {
				dst = n
			} else {
				for i := range n {
					if patternRunes[idx] == m {
						break
					}
					idx = (i + start + 1) % n
					dst += 1
				}
			}
			if dst >= currCharMaxDist.Distance {
				currCharMaxDist.Character = m
				currCharMaxDist.Distance = dst
			}
		}
		counter[currCharMaxDist.Character]--
		total += currCharMaxDist.Distance
		curr = currCharMaxDist.Character
		// delete counter[c] if there aren't any more
		maps.DeleteFunc(counter, func(k rune, v int) bool {
			return v == 0
		})
	}
	return total
}
