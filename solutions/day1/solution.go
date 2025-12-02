// Solution for Day 1, Part 1 of Advent of Code 2025
package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

const TOTAL_DIAL_POSITIONS = 100
const DIAL_START = 50
const DIAL_CHECK_POINT = 0

func SolvePart1() (int, error) {
	file, err := os.Open("solutions/day1/inputs/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var currentPosition int64 = DIAL_START
	var timesAtCheckPoint int = 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		direction := line[0]
		distance := line[1:]

		fmt.Printf("Direction: %c, Distance: %s\n", direction, distance)

		distanceInt, err := strconv.ParseInt(distance, 10, 32)
		actualDistance := distanceInt % TOTAL_DIAL_POSITIONS

		// Handle rollover
		timesAtCheckPoint += int(distanceInt / TOTAL_DIAL_POSITIONS)

		if err != nil {
			log.Fatal(err)
		}

		previousPosition := currentPosition

		if direction == 'L' {
			currentPosition -= actualDistance

			if currentPosition < 0 {
				currentPosition += TOTAL_DIAL_POSITIONS

				if previousPosition != DIAL_CHECK_POINT {
					fmt.Printf("Rollover occurred!\n")
					timesAtCheckPoint++
				}
			}
		}
		if direction == 'R' {
			currentPosition += actualDistance

			if currentPosition >= TOTAL_DIAL_POSITIONS {
				if math.Abs(float64(currentPosition)) != float64(TOTAL_DIAL_POSITIONS) {
					fmt.Printf("Rollover occurred!\n")
					timesAtCheckPoint++
				}

				currentPosition -= TOTAL_DIAL_POSITIONS
			}
		}

		fmt.Printf("Current Position: %d\n", currentPosition)

		if currentPosition == DIAL_CHECK_POINT {
			fmt.Printf("Reached Check Point!\n")
			timesAtCheckPoint++
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Total times at check point: %d\n", timesAtCheckPoint)

	return timesAtCheckPoint, nil
}

func main() {
	SolvePart1()
}
