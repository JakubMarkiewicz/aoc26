package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
)

//go:embed input.txt
var input string

func main() {
	inputData := []int{}

	val := ""
	for _, c := range input {
		if string(c) == "\n" {
			intVal, _ := strconv.Atoi(string(val))
			inputData = append(inputData, intVal)
			val = ""
		} else {
			val += string(c)
		}
	}

	counts := make(map[int]int)

	for _, v := range inputData {
		counts[v]++
	}

	type Entry struct {
		Key   int
		Value int
	}

	countsArr := []Entry{}

	for k, v := range counts {
		countsArr = append(countsArr, Entry{Key: k, Value: v})
	}

	slices.SortFunc(countsArr, func(a, b Entry) int {
		return b.Value - a.Value
	})

	fmt.Printf("Most common: %d\n", countsArr[0].Key*countsArr[1].Key*countsArr[2].Key)
	fmt.Printf("Least common: %d\n", countsArr[len(countsArr)-1].Key*countsArr[len(countsArr)-2].Key*countsArr[len(countsArr)-3].Key)

}
