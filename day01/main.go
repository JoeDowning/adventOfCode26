package main

import (
	"strconv"
	"strings"
)

func main() {
	inputArray := strings.Split(inputString, "\n")
	idTotals := map[string]int{}
	topTotals := map[string]int{}

	compareToTopTotals := func(newID string, newTotal int) {
		if len(topTotals) < 3 {
			topTotals[newID] = newTotal
			return
		}

		valueToRemove := []string{}
		for key, value := range topTotals {
			if value < newTotal {
				valueToRemove = append(valueToRemove, key)
			}
		}

		switch len(valueToRemove) {
		case 0:
			return
		case 1:
			delete(topTotals, valueToRemove[0])
		default:
			var lowestTopTotal string
			lowestTopTotal = valueToRemove[0]
			for _, value := range valueToRemove {
				if topTotals[lowestTopTotal] > topTotals[value] {
					lowestTopTotal = value
				}
			}
			delete(topTotals, lowestTopTotal)
		}
		topTotals[newID] = newTotal
	}

	for _, id := range inputArray {
		idTotal, ok := idTotals[id]
		if !ok {
			idTotal = 1
		} else {
			idTotal += 1
		}

		idTotals[id] = idTotal
		compareToTopTotals(id, idTotal)
	}

	answerTotal := 1
	for id, count := range topTotals {
		println(id, count)
		idInt, _ := strconv.Atoi(id)
		answerTotal = answerTotal * idInt
	}
	println(answerTotal)
}
