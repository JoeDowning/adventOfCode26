package main

import (
	"fmt"
	"strconv"
	"strings"
)

// part2
func main() {
	lines := strings.Split(strings.TrimSpace(inputString), "\n")

	counts := make(map[string]int)
	for _, line := range lines {
		id := strings.TrimSpace(line)
		if id != "" {
			counts[id]++
		}
	}

	type item struct {
		id    string
		count int
	}
	var items []item
	for id, count := range counts {
		items = append(items, item{id: id, count: count})
	}

	for i := 0; i < len(items)-1; i++ {
		minIdx := i
		for j := i + 1; j < len(items); j++ {
			if items[j].count < items[minIdx].count {
				minIdx = j
			}
		}
		items[i], items[minIdx] = items[minIdx], items[i]
	}

	answerTotal := 1
	limit := 3
	if len(items) < limit {
		limit = len(items)
	}

	for i := 0; i < limit; i++ {
		fmt.Printf("%s, %d\n", items[i].id, items[i].count)
		idInt, _ := strconv.Atoi(items[i].id)
		answerTotal *= idInt
	}

	fmt.Println("Final Answer:", answerTotal)
}

func mainPart1() {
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
