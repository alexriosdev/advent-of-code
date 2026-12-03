package main

import (
	"advent-of-code/utils"
	"fmt"
)

func main() {
	lines, _ := utils.ReadLines("2026/day03/input.txt")
	fmt.Println("2026 Day 03 Solution")
	fmt.Printf("Part 1: %v\n", part1(lines))
	fmt.Printf("Part 2: %v\n", part2(lines))
}

func part1(lines []string) int {
	grid := linesToGrid(lines)
	sum := 0
	for i, row := range grid {
		for j, c := range row {
			if c == '#' {
				sum += countSquares(grid, i, j)
			}
		}
	}
	return sum
}

func part2(lines []string) int {
	return len(lines)
}

func countSquares(grid [][]rune, i, j int) int {
	rows, cols := len(grid), len(grid[0])
	count, k := 0, 1
	for i+k < rows && j+k < cols {
		if grid[i+k][j] == '#' &&
			grid[i][j+k] == '#' &&
			grid[i+k][j+k] == '#' {
			count++
		}
		k++
	}
	return count
}

func linesToGrid(lines []string) [][]rune {
	grid := [][]rune{}
	for _, line := range lines {
		grid = append(grid, []rune(line))
	}
	return grid
}
