package main

import (
	"advent-of-code/utils"
	"testing"
)

func TestPart1(t *testing.T) {
	lines1, _ := utils.ReadLines("input_test1.txt")
	lines2, _ := utils.ReadLines("input_test2.txt")
	lines3, _ := utils.ReadLines("input_test3.txt")
	lines4, _ := utils.ReadLines("input_test4.txt")
	lines5, _ := utils.ReadLines("input.txt")
	tests := []struct {
		input    []string
		expected int
	}{
		{lines1, 1},
		{lines2, 2},
		{lines3, 5},
		{lines4, 30},
		{lines5, 377},
	}
	for _, test := range tests {
		result := part1(test.input)
		if result != test.expected {
			t.Errorf("Result %v not equal to expected %v", result, test.expected)
		}
	}
}

func TestPart2(t *testing.T) {
	lines1, _ := utils.ReadLines("input_test5.txt")
	lines2, _ := utils.ReadLines("input_test6.txt")
	lines3, _ := utils.ReadLines("input_test7.txt")
	lines4, _ := utils.ReadLines("input_test8.txt")
	lines5, _ := utils.ReadLines("input.txt")
	tests := []struct {
		input    []string
		expected int
	}{
		{lines1, 1},
		{lines2, 6},
		{lines3, 5},
		{lines4, 196},
		{lines5, 1773},
	}
	for _, test := range tests {
		result := part2(test.input)
		if result != test.expected {
			t.Errorf("Result %v not equal to expected %v", result, test.expected)
		}
	}
}

func BenchmarkPart1(b *testing.B) {
	lines, _ := utils.ReadLines("input.txt")
	for n := 0; n < b.N; n++ {
		part1(lines)
	}
}

func BenchmarkPart2(b *testing.B) {
	lines, _ := utils.ReadLines("input.txt")
	for n := 0; n < b.N; n++ {
		part2(lines)
	}
}
