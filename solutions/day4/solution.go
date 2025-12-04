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
const MOVED_PAPER_ROLL = 'x'
const EMPTY_SPACE = '.'

type Field [][]rune

func countAdjacent(field Field) int {
	total := 0

	for rowIndex := 0; rowIndex < len(field); rowIndex++ {
		for colIndex := 0; colIndex < len(field[rowIndex]); colIndex++ {
			if field[rowIndex][colIndex] != PAPER_ROLL {
				continue
			}
			adjacentCount := countPaperRolls(field, rowIndex, colIndex)

			if adjacentCount < ACCESSIBLE_COUNT {
				total++

				field[rowIndex][colIndex] = MOVED_PAPER_ROLL
			}
		}
	}

	return total
}

func countPaperRolls(field Field, rowIndex int, colIndex int) int {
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
			if field[adjRow][adjCol] == PAPER_ROLL || field[adjRow][adjCol] == MOVED_PAPER_ROLL {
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

	field := Field{}

	// Read each line and calculate joltage
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		runes := []rune(line)

		// fmt.Printf("Processing line: %s\n", line)
		field = append(field, runes)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	printField(field)
	totalPaperRolls := 0

	currentlyAccessibleRolls := countAdjacent(field)

	for currentlyAccessibleRolls > 0 {
		totalPaperRolls += currentlyAccessibleRolls
		field = removeMovedRolls(field)

		currentlyAccessibleRolls = countAdjacent(field)
		printField(field)
	}

	fmt.Printf("Total paper rolls accessible: %d\n", totalPaperRolls)

	return totalPaperRolls, nil
}

func main() {
	Solve()
}

func printField(field Field) {
	fmt.Println("Field state:")
	for _, row := range field {
		for _, cell := range row {
			fmt.Printf("%c", cell)
		}
		fmt.Println()
	}
}

func removeMovedRolls(field Field) Field {
	for rowIndex := 0; rowIndex < len(field); rowIndex++ {
		for colIndex := 0; colIndex < len(field[rowIndex]); colIndex++ {
			if field[rowIndex][colIndex] == MOVED_PAPER_ROLL {
				field[rowIndex][colIndex] = EMPTY_SPACE
			}
		}
	}

	return field
}
