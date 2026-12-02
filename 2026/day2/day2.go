package day2

import (
	"fmt"
	"slices"
	"strings"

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

	programMap := make(map[string]int) // instructions and their counts
	moves := 0
	cursor := "r" // start at the front, r

	reorderedProgram := strings.Builder{}
	reorderedProgram.Grow(len(program))

	for _, pos := range program {
		programMap[string(pos)] += 1
	}

	for range program {
		// the farthest instruction == cursor, the closest instruction is cursor + 1. To model this, we should instead think about the closest instruction as cursor - 5
		// if cursor == g, the sorted instructions are g,y,o,r,v,b respectively.
		// to do this we:
		// [r o y g b v] -> [r o y g] + [b v] - split at our cursor. everything to the left is descending until index=0
		//        ^                            - everything to the right is increasing
		// [g y o r] + [v b] - reversing the slices split at cursor gives us the points in order from furthest to closest, reading left to right
		// [g y o r v b] - we can now walk this list and check the programMap containing the instructions left to use, using the first one we see since thats the largest distance

		cursorIdx, _ := waypointMap[cursor]

		pointIdx := cursorIdx - 1 // the map is indexed from 1 so we need to get our 0 index into the slice
		points := []string{"r", "o", "y", "g", "b", "v"}

		slices.Reverse(points[:pointIdx+1])
		slices.Reverse(points[pointIdx+1:])

		for _, instruction := range points {
			remain, _ := programMap[instruction]
			if remain > 0 {
				reorderedProgram.WriteString(instruction)
				programMap[instruction]--
				moves += distance(waypointMap, cursor, instruction)
				cursor = instruction
				break
			}
		}
	}

	fmt.Println("total moves: ", moves)
	fmt.Println("reordered to: ", reorderedProgram.String())
}

func distance(mp map[string]int, curr, target string) int {
	cursor := curr

	targetIdx, _ := mp[target]
	cursorIdx, _ := mp[curr]
	distance := 0

	if targetIdx <= cursorIdx { //  need to wrap
		distance += len(mp) - cursorIdx + 1 // move to end of map + 1 to go back to r
		cursor = "r"
	}

	// calculate the distance to where we need to go
	cursorIdx, _ = mp[cursor]

	distance += targetIdx - cursorIdx

	return distance
}
