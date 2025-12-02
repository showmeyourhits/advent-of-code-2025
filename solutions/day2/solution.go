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

func getDivisors(n int) []int {
	divisors := []int{}
	for i := 1; i <= n/2; i++ {
		if n%i == 0 {
			divisors = append(divisors, i)
		}
	}
	return divisors
}

func checkIfIdIsInvalid(id int) bool {
	idStr := strconv.Itoa(id)
	length := len(idStr)

	lenghtDivisors := getDivisors(length)

	for _, divisor := range lenghtDivisors {
		substr := idStr[:divisor]
		repeated := strings.Repeat(substr, length/divisor)
		if repeated == idStr {
			return true
		}
	}

	return false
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
