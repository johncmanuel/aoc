package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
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

func createCounter(lines []string) map[int]int {
	counter := make(map[int]int)
	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			panic("bruh")
		}
		// if num in counter, icnrement count
		if count, ok := counter[num]; ok {
			counter[num] = count + 1
		} else {
			counter[num] = 0
		}
	}
	return counter
}

func soln1(lines []string) int {
	counter, freq := createCounter(lines), 1
	// fmt.Println(counter)

	// Sort map by descending (later ascending in part 2)
	// https://stackoverflow.com/a/79693552
	highest := slices.SortedFunc(maps.Keys(counter), func(a, b int) int { return cmp.Compare(counter[b], counter[a]) })
	for _, n := range highest[:3] {
		freq = freq * n
	}
	return freq
}

func soln2(lines []string) int {
	counter, freq := createCounter(lines), 1
	lowest := slices.SortedFunc(maps.Keys(counter), func(a, b int) int { return cmp.Compare(counter[a], counter[b]) })
	for _, n := range lowest[:3] {
		freq = freq * n
	}
	return freq

}
