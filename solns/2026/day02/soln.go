package main

import (
	"fmt"
	"log"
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

func soln1(lines []string) int {
	fmt.Println(lines, pattern)
	line := lines[0] // only 1 line to be expected
	patternRunes := []rune(pattern)
	total, curr, n := 0, patternRunes[0], len(pattern)
	// ill come up with a math way later (prob is possible idk)
	for _, wp := range line {
		dst := 0
		// travel at most n times to get next wp, then calc dist. if we found the wp early, stop
		start := strings.IndexRune(pattern, curr)
		fmt.Println("curr", string(curr), "wp", string(wp), "start", start)
		if curr == wp {
			dst = n
			curr = wp
		} else {
			idx := start
			for i := range n {
				if patternRunes[idx] == wp {
					fmt.Println("patternRunes[idx]", string(patternRunes[idx]), "idx", idx)
					fmt.Println("break after", i, "times")
					break
				}
				idx = (i + start + 1) % n
				fmt.Println("idx", idx, "char", string(patternRunes[idx]))
				dst += 1
			}
			curr = patternRunes[idx]
		}
		total += dst
		fmt.Println("curr", string(curr), "dst travelled", dst)
	}
	return total
}

func soln2(lines []string) int {
	// TODO: Solve part 2.
	return 0
}
