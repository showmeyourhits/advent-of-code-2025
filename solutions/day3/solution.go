// Solution for Day 1, Part 1 of Advent of Code 2025
package main

import (
	"bufio"
	"fmt"
	"log"

	// "math"
	"os"
	"strconv"
	"strings"
)

const BATTERIES_COUNT = 12

func getJoltage(line string) int {
	splittedLine := strings.Split(line, "")

	var batteriesIndices []int
	for batteryIndex := 0; batteryIndex < BATTERIES_COUNT; batteryIndex++ {
		initialIndex := 0

		if batteryIndex > 0 {
			initialIndex = batteriesIndices[batteryIndex-1] + 1
		}

		selectedIndex := -1
		maxDigit := -1

		for i := initialIndex; i < len(splittedLine)-(BATTERIES_COUNT-batteryIndex-1); i++ {
			stringDigit := splittedLine[i]
			digit, err := strconv.Atoi(stringDigit)
			if err != nil {
				log.Fatal(err)
			}

			if digit > maxDigit {
				maxDigit = digit
				selectedIndex = i
			}
		}

		batteriesIndices = append(batteriesIndices, selectedIndex)
	}

	joltageStr := ""
	for _, batteryIndex := range batteriesIndices {
		joltageStr += splittedLine[batteryIndex]
	}

	joltage, err := strconv.Atoi(joltageStr)

	if err != nil {
		log.Fatal(err)
	}

	return joltage
}

func Solve() (int, error) {
	file, err := os.Open("solutions/day3/inputs/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	sumOfJoltages := 0

	// Read each line and calculate joltage
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		fmt.Printf("Processing line: %s\n", line)
		joltage := getJoltage(line)
		fmt.Printf("Calculated joltage: %d\n", joltage)
		sumOfJoltages += joltage
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Sum of joltages: %d\n", sumOfJoltages)

	return sumOfJoltages, nil
}

func main() {
	Solve()
}
