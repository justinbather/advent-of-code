package day1

import (
	"container/heap"
	"fmt"
	"slices"
	"strconv"
	"time"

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

	sortArr, sortTime := smallSort(arr)
	sortProduct := sortArr[0].id * sortArr[1].id * sortArr[2].id

	heapArr, heapTime := heapSort(arr)
	heapProduct := heapArr[0].id * heapArr[1].id * heapArr[2].id

	fmt.Println("Heap Product: ", heapProduct)
	fmt.Printf("Min heap Took: %d nanos\n", heapTime)

	fmt.Println("Sort Product: ", sortProduct)
	fmt.Printf("Min heap Took: %d nanos\n", sortTime)
}

type entryHeap []entry

func (e entryHeap) Len() int           { return len(e) }
func (e entryHeap) Less(i, j int) bool { return e[i].count > e[j].count }
func (e entryHeap) Swap(i, j int)      { e[i], e[j] = e[j], e[i] }
func (e *entryHeap) Push(x any)        { *e = append(*e, x.(entry)) }
func (e *entryHeap) Pop() any {
	old := *e
	n := len(old)
	x := old[n-1]
	*e = old[:n-1]

	return x
}

func heapSort(entries []entry) ([]entry, int64) {
	t := time.Now()

	h := entryHeap(entries)

	heap.Init(&h) // O(m) heapify call

	var out []entry

	for i := 0; i < 3 && h.Len() > 0; i++ {
		out = append(out, heap.Pop(&h).(entry))
	}

	return out, time.Since(t).Nanoseconds()
}

// O(m * k) where k is the number of entries we need the product of, m is the number of unique ids found in n, the given input file
func smallSort(entries []entry) ([]entry, int64) {
	t := time.Now()
	var top [3]entry // top[0] is the largest
	n := 0           // how many slots are filled

	for _, e := range entries {
		if n < 3 {
			top[n] = e
			n++
		} else if e.count > top[2].count {
			top[2] = e
		} else {
			continue
		}
		// bubble the new entry up into position
		for i := n - 1; i > 0 && top[i].count > top[i-1].count; i-- {
			top[i], top[i-1] = top[i-1], top[i]
		}
	}
	took := time.Since(t).Nanoseconds()
	return top[:n], took
}

// First iteration, more of a brute force
// O(n log n) Introsort under the hood, about 5x slower than the min heap implementation
func sort(arr []entry) int64 {
	t := time.Now()

	//O (n log n) worst case, uses introsort which is based on quicksort , falling back to heapsort after log(n) recursion levels
	slices.SortFunc(arr, func(a entry, b entry) int { return b.count - a.count })

	return time.Since(t).Nanoseconds()
}

type entry struct {
	count int
	id    int
}
