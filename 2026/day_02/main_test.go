package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var data = map[string]int{
	"obbvb":  16,
	"roygbv": 11,
	"vbgyor": 30,
	"vvvvvv": 35,
}

func TestPart1(t *testing.T) {
	for d, expected := range data {
		assert.Equal(t, expected, part1(d), "Failed testing part 1")
	}
}

var data2 = map[string]int{
	"vrvbvg":             33,
	"groovyyoyo":         55,
	"roygbvroygbvroygbv": 103,
}

func TestPart2(t *testing.T) {
	// for d, expected := range data {
	// 	assert.Equal(t, "obbvb", part2(d), "Failed testing part 2")
	// }
}
