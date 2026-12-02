package main

import (
	"advent-of-code/utils"
	"fmt"
)

func main() {
	line, _ := utils.ReadLine("2026/day02/input.txt")
	fmt.Println("2026 Day 02 Solution")
	fmt.Printf("Part 1: %v\n", part1(line))
	fmt.Printf("Part 2: %v\n", part2(line))
}

func part1(line string) int {
	program := []rune(line)
	return findDistSum(program)
}

func part2(line string) int {
	program := []rune(line)
	freq := map[rune]int{}
	for _, c := range program {
		freq[c]++
	}
	program = []rune{}
	for _, c := range "rvbgyo" {
		for freq[c] > 0 {
			program = append(program, c)
			freq[c]--
		}
	}
	return findDistSum(program)
}

func findDistSum(program []rune) int {
	waypoints := []rune("roygbv")
	i, j := 0, 0
	dist, sum := 0, 0
	for {
		i++
		dist++
		idx := i % len(waypoints)
		if j <= len(program)-1 && waypoints[idx] == program[j] {
			j++
			sum += dist
			dist = 0
		}
		if j > len(program)-1 {
			break
		}
	}
	return sum
}
