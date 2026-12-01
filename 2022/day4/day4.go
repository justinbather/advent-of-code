package day4

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Run(test bool) {

	inputFile := "input.txt"
	if test {
		inputFile = "input-test.txt"
	}

	path := "inputs/day4/" + inputFile

	f := open(path)

	s := bufio.NewScanner(f)

	sum := 0
	for s.Scan() {
		pairs := parseLine(s.Text())
		if rangeOverlaps(pairs[0][0], pairs[0][1], pairs[1][0], pairs[1][1]) || rangeOverlaps(pairs[1][0], pairs[1][1], pairs[0][0], pairs[0][1]) {
			sum++
		}
	}

	fmt.Println(sum)
}

func parseLine(line string) [][]int {
	pairs := strings.Split(line, ",")
	elf1Range := strings.Split(pairs[0], "-")
	elf1Val1, _ := strconv.Atoi(elf1Range[0])
	elf1Val2, _ := strconv.Atoi(elf1Range[1])

	elf2Range := strings.Split(pairs[1], "-")
	elf2Val1, _ := strconv.Atoi(elf2Range[0])
	elf2Val2, _ := strconv.Atoi(elf2Range[1])

	return [][]int{{elf1Val1, elf1Val2}, {elf2Val1, elf2Val2}}
}

func rangeOverlaps(elf1Start, elf1End, elf2Start, elf2End int) bool {
	return elf1Start <= elf2End && elf1End >= elf2Start
}

func open(path string) *os.File {
	f, err := os.Open(path)

	if err != nil {
		panic(err)
	}

	return f
}
