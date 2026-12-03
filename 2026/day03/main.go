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
	grid := linesToGrid(lines)
	sum := 0
	for i, row := range grid {
		for j := range row {
			sum += countSquaresWithRotation(grid, i, j)
		}
	}
	return sum
}

func countSquares(grid [][]rune, i, j int) int {
	rows, cols := len(grid), len(grid[0])
	count := 0
	for k := 1; i+k < rows && j+k < cols; k++ {
		if grid[i+k][j] == '#' &&
			grid[i][j+k] == '#' &&
			grid[i+k][j+k] == '#' {
			count++
		}
	}
	return count
}

func countSquaresWithRotation(grid [][]rune, i, j int) int {
	rows, cols := len(grid), len(grid[0])
	count := 0
	for k := 1; i+k < rows && j+k < cols; k++ {
		for l := 0; l < k; l++ {
			if grid[i][j+l] == '#' &&
				grid[i+l][j+k] == '#' &&
				grid[i+k][j+k-l] == '#' &&
				grid[i+k-l][j] == '#' {
				count++
			}
		}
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
