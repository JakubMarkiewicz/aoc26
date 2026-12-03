package main

import (
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input string

func main() {
	moves := 0
	order := []byte{'r', 'o', 'y', 'g', 'b', 'v'}

	posMap := make(map[byte]int)

	for idx, v := range order {
		posMap[v] = idx
	}

	for idx := range input {
		b := input[idx]
		currPos := moves % len(order)

		bPos, ok := posMap[b]

		if !ok {
			break
		}

		if bPos > currPos {
			moves += bPos - currPos
		} else {
			moves += len(order) - (currPos - bPos)
		}

	}

	fmt.Printf("Part1: %d\n", moves)

	inputMap := make(map[byte]int)

	for idx := range input {
		inputMap[input[idx]]++
	}

	farthest := 0
	currIdx := 0

	if v := inputMap['r']; v > 0 {
		farthest += (v * len(order))
	}

	for idx := len(order) - 1; idx > 0; idx-- {
		c := inputMap[order[idx]]
		if c == 0 {
			continue
		}

		if idx > currIdx {
			farthest += idx - currIdx
		} else {
			farthest += len(order) - (currIdx - idx)
		}

		farthest += len(order) * (c - 1)
		currIdx = idx

	}

	fmt.Printf("Part2: %d\n", farthest)
}
