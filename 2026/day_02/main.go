package main

import (
	_ "embed"
	"flag"
	"fmt"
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

const pattern = "roygbv"

func part1(data string) int {
	ring := buildRing(pattern)
	from := 'r'
	totalDistance := 0
	for _, to := range data {
		d := ring.Distance(from, to)
		totalDistance += d
		fmt.Printf("[DEBUG] from %s to %s distance is %d\n", string(from), string(to), d)
		from = to
	}
	return totalDistance
}

func part2(data string) int {
	ring := buildRing(pattern)
	count := map[rune]int{}
	for _, to := range data {
		count[to]++
	}
	distance := 6 * count['r']
	from := 'r'
	invertedPartner := "vbgyo"
	for _, to := range invertedPartner {
		if count[to] > 0 {
			distance += ring.Distance(from, to)
			distance += 6 * (count[to] - 1)
			from = to
		}
	}

	return distance
}

func buildRing(s string) *runeBuffer {
	rb := NewRuneBuffer(len(s))
	for _, w := range s {
		rb.Add(w)
	}
	return rb
}
