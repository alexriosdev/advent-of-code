package main

import (
	"advent-of-code/utils"
	"fmt"
	"strings"
)

func main() {
	lines, _ := utils.ReadLines("2026/day04/input.txt")
	fmt.Println("2026 Day 04 Solution")
	fmt.Printf("Part 1: %v\n", part1(lines))
	fmt.Printf("Part 2: %v\n", part2(lines))
}

func part1(lines []string) int {
	sum := 0
	for _, line := range lines {
		sum += countSubstrings(line)
	}
	return sum
}

func part2(lines []string) int {
	return countSubstrings(strings.Join(lines, ""))
}

func countSubstrings(s string) int {
	for n := 1; n <= len(s); n++ {
		if isValid(s, n) {
			return n
		}
	}
	return -1
}

func isValid(s string, n int) bool {
	for i := 0; i < n; i++ {
		seen := map[byte]bool{}
		for j := i; j < len(s); j += n {
			c := s[j]
			if c != '?' {
				seen[c] = true
				if len(seen) > 1 {
					return false
				}
			}
		}
	}
	return true
}
