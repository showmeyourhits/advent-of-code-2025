// Solution for Day 2, Part 1 of Advent of Code 2025
package main

import (
	"bufio"
	"fmt"
	"log"

	// "math"
	"os"
)

const ACCESSIBLE_COUNT = 4
const PAPER_ROLL = '@'

func countAdjacent(field []string) int {
	total := 0

	for rowIndex := 0; rowIndex < len(field); rowIndex++ {
		for colIndex := 0; colIndex < len(field[rowIndex]); colIndex++ {
			if field[rowIndex][colIndex] != PAPER_ROLL {
				continue
			}
			adjacentCount := countPaperRolls(field, rowIndex, colIndex)
			if adjacentCount < ACCESSIBLE_COUNT {
				total++
			}
		}
	}

	return total
}

func countPaperRolls(field []string, rowIndex int, colIndex int) int {
	adjacentOffsets := [][2]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1} /*{0,0},*/, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}

	adjacentCount := 0

	for _, offset := range adjacentOffsets {
		adjRow := rowIndex + offset[0]
		adjCol := colIndex + offset[1]

		if adjRow >= 0 && adjRow < len(field) && adjCol >= 0 && adjCol < len(field[adjRow]) {
			if field[adjRow][adjCol] == PAPER_ROLL {
				adjacentCount++
			}
		}
	}

	return adjacentCount
}

func Solve() (int, error) {
	file, err := os.Open("solutions/day4/inputs/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	field := []string{}

	// Read each line and calculate joltage
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		fmt.Printf("Processing line: %s\n", line)
		field = append(field, line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	totalPaperRolls := countAdjacent(field)

	fmt.Printf("Total paper rolls accessible: %d\n", totalPaperRolls)

	return totalPaperRolls, nil
}

func main() {
	Solve()
}
