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

func soln1(lines []string) int {
	// TODO: Solve part 1.
	return 0
}

func soln2(lines []string) int {
	// TODO: Solve part 2.
	return 0
}
