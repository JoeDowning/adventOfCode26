package main

import (
	"fmt"
	"strings"
)

var (
	colours = map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
)

func main() {
	partTwo()
}

func partOne() {
	sequence := strings.Split(input, "")
	var currentColour, totalSteps int
	for _, nextColour := range sequence {
		if colours[nextColour] > currentColour {
			totalSteps += colours[nextColour] - currentColour
		} else {
			totalSteps += 6 - (currentColour - colours[nextColour])
		}
		currentColour = colours[nextColour]
	}
	fmt.Println(totalSteps)
}

func partTwo() {
	sequence := strings.Split(input, "")
	colourDistribution := map[string]int{}
	for _, nextColour := range sequence {
		colourDistribution[nextColour]++
	}

	currentColour := "r"
	totalSteps := 0
	for len(colourDistribution) > 0 {
		if count, ok := colourDistribution[currentColour]; ok {
			totalSteps += count * 6
			delete(colourDistribution, currentColour)
			continue
		}

		maxDist := 0
		furthestColour := ""
		fromIdx := colours[currentColour]

		for c := range colourDistribution {
			toIdx := colours[c]
			dist := (toIdx - fromIdx + 6) % 6
			if dist == 0 {
				dist = 6
			}
			if dist > maxDist {
				maxDist = dist
				furthestColour = c
			}
		}

		totalSteps += maxDist
		colourDistribution[furthestColour]--
		if colourDistribution[furthestColour] == 0 {
			delete(colourDistribution, furthestColour)
		}
		currentColour = furthestColour
	}

	fmt.Println(totalSteps)
}
