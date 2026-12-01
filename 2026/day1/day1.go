package day1

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/justinbather/advent-of-code/2026/internal"
)

func Run(test bool) {
	input := "day1/input.txt"
	if test {
		input = "day1/test.txt"
	}
	s, err := internal.NewScanner(input)
	if err != nil {
		panic(err)
	}

	seen := make(map[string]int)
	// O(n)
	for s.Scan() {
		line := s.Text()
		seen[line] += 1
	}

	var arr []entry

	//O(n) again... -> 0(2n)
	for itemId, count := range seen {
		id, _ := strconv.Atoi(itemId)
		arr = append(arr, entry{count: count, id: id})
	}

	slices.SortFunc(arr, func(a entry, b entry) int { return a.count - b.count })

	product := arr[0].id * arr[1].id * arr[2].id

	fmt.Println(product)
}

type entry struct {
	count int
	id    int
}
