package main

import (
	"cmp"
	_ "embed"
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputData string

func main() {
	var part int
	flag.IntVar(&part, "part", 1, "part 1 or 2")
	flag.Parse()

	fmt.Println("Running part", part)

	if part == 1 {
		fmt.Println(part1(inputData))
	} else {
		fmt.Println(part2(inputData))
	}
}

func part1(data string) string {
	uniqueItems := countAndSort(data)

	var product uint64 = 1
	for i := range 3 {
		topInt, err := strconv.ParseUint(uniqueItems[len(uniqueItems)-1-i], 10, 0)
		if err != nil {
			return "FAIL"
		}
		product *= topInt
	}
	return fmt.Sprintf("%d", product)
}

func part2(data string) string {
	uniqueItems := countAndSort(data)

	var product uint64 = 1
	for i := range 3 {
		topInt, err := strconv.ParseUint(uniqueItems[i], 10, 0)
		if err != nil {
			return "FAIL"
		}
		product *= topInt
	}
	return fmt.Sprintf("%d", product)
}

func countAndSort(data string) []string {
	countByItem := map[string]int{}
	uniqueItems := []string{}

	for _, item := range strings.Split(data, "\n") {

		// update counters
		if countByItem[item] == 0 {
			countByItem[item] = 1
			uniqueItems = append(uniqueItems, item)
		} else {
			countByItem[item] += 1
		}
	}

	itemCmp := func(a, b string) int {
		return cmp.Compare(countByItem[a], countByItem[b])
	}

	slices.SortFunc(uniqueItems, itemCmp)
	return uniqueItems
}
