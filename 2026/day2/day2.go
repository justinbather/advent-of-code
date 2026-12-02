package day2

import (
	"fmt"

	"github.com/justinbather/advent-of-code/2026/internal"
)

func Run(test bool) {

	input := "day2/input.txt"
	if test {
		input = "day2/test.txt"
	}

	s, err := internal.NewScanner(input)
	if err != nil {
		panic(err)
	}

	// only have one line
	s.Scan()
	program := s.Text()

	waypointMap := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
	moves := 0
	cursor := "r"

	//obbvb
	for _, pos := range program {
		targetIdx, _ := waypointMap[string(pos)]
		cursorIdx, _ := waypointMap[cursor]

		if targetIdx <= cursorIdx { //  need to wrap
			moves += len(waypointMap) - cursorIdx + 1 // move to end of map + 1 to go back to r
			cursor = "r"
		}

		// calculate the distance to where we need to go
		cursorIdx, _ = waypointMap[cursor]

		dist := targetIdx - cursorIdx

		moves += dist
		cursor = string(pos)
		fmt.Println(dist, cursor)
	}

	fmt.Println("total moves: ", moves)

}
