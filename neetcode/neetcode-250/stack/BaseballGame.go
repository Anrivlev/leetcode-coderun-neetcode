//go:build ignore

package main

import (
	"strconv"
)

func calPoints(operations []string) int {
	record := []int{}
	for _, operation := range operations {
		switch operation {
		case "+":
			score := record[len(record)-1] + record[len(record)-2]
			record = append(record, score)

		case "D":
			score := 2 * record[len(record)-1]
			record = append(record, score)
		case "C":
			record = record[:len(record)-1]
		default:
			score, err := strconv.ParseInt(operation, 10, 32)
			if err != nil {
				panic(err)
			}
			record = append(record, int(score))
		}
	}
	total := 0
	for _, score := range record {
		total += score
	}
	return total
}
