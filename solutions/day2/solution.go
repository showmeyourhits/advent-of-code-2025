// Solution for Day 1, Part 1 of Advent of Code 2025
package main

import (
	"bufio"
	"fmt"
	"log"
	"strings"

	// "math"
	"os"
	"strconv"
)

func checkIfIdIsInvalid(id int) bool {
	idStr := strconv.Itoa(id)
	length := len(idStr)

	if length%2 != 0 {
		return false
	}
	midpoint := length / 2

	firstHalf := idStr[:midpoint]
	secondHalf := idStr[midpoint:]

	return firstHalf == secondHalf
}

func Solve() (int, error) {
	file, err := os.Open("solutions/day2/inputs/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Just read one line
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Text()

	rawRanges := strings.Split(line, ",")

	invalidIdsSum := 0

	for _, rawRange := range rawRanges {
		bounds := strings.Split(rawRange, "-")

		start, err := strconv.Atoi(bounds[0])
		if err != nil {
			log.Fatal(err)
		}
		end, err := strconv.Atoi(bounds[1])
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Start: %d, End: %d\n", start, end)

		for i := start; i <= end; i++ {
			if checkIfIdIsInvalid(i) {
				invalidIdsSum += i
				fmt.Printf("ID %d is invalid\n", i)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Sum of invalid IDs: %d\n", invalidIdsSum)

	return invalidIdsSum, nil
}

func main() {
	Solve()
}
