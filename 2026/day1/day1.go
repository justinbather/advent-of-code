package day1

import (
	"fmt"
	"sort"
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
	for s.Scan() {
		line := s.Text()
		_, ok := seen[line]
		if ok {
			seen[line] += 1
		} else {
			seen[line] = 1
		}
	}

	var arr []entry

	for itemId, count := range seen {
		id, _ := strconv.Atoi(itemId)
		arr = append(arr, entry{count: count, id: id})
	}

	sort.Slice(arr, func(i, j int) bool { return arr[i].count > arr[j].count })

	product := arr[0].id * arr[1].id * arr[2].id

	fmt.Println(product)
}

type entry struct {
	count int
	id    int
}
