package main

import (
	"advent-of-code/utils"
	"testing"
)

func TestPart1(t *testing.T) {
	line, _ := utils.ReadLine("input.txt")
	tests := []struct {
		input    string
		expected int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
		{line, 3384},
	}
	for _, test := range tests {
		result := part1(test.input)
		if result != test.expected {
			t.Errorf("Result %v not equal to expected %v", result, test.expected)
		}
	}
}

func TestPart2(t *testing.T) {
	line, _ := utils.ReadLine("input.txt")
	tests := []struct {
		input    string
		expected int
	}{
		{line, 0},
	}
	for _, test := range tests {
		result := part2(test.input)
		if result != test.expected {
			t.Errorf("Result %v not equal to expected %v", result, test.expected)
		}
	}
}

func BenchmarkPart1(b *testing.B) {
	line, _ := utils.ReadLine("input.txt")
	for n := 0; n < b.N; n++ {
		part1(line)
	}
}

func BenchmarkPart2(b *testing.B) {
	line, _ := utils.ReadLine("input.txt")
	for n := 0; n < b.N; n++ {
		part2(line)
	}
}
