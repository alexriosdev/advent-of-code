package main

import (
	"advent-of-code/utils"
	"fmt"
	"sort"
)

func main() {
	lines, _ := utils.ReadLines("2026/day01/input.txt")
	fmt.Println("2026 Day 01 Solution")
	fmt.Printf("Part 1: %v\n", part1(lines))
	fmt.Printf("Part 2: %v\n", part2(lines))
}

func part1(lines []string) int {
	ids := sortIdsByFrequency(lines)
	return ids[0] * ids[1] * ids[2]
}

func part2(lines []string) int {
	ids := sortIdsByFrequency(lines)
	n := len(ids)
	return ids[n-1] * ids[n-2] * ids[n-3]
}

func sortIdsByFrequency(lines []string) []int {
	freq := map[int]int{}
	for _, line := range lines {
		id := utils.StrToInt(line)
		freq[id]++
	}
	ids := []int{}
	for id := range freq {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return freq[ids[i]] > freq[ids[j]]
	})
	return ids
}
