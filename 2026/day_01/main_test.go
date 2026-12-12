package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const data = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	assert.Equal(t, "186276", part1(data), "Failed testing part 1")
}

func TestPart2(t *testing.T) {
	assert.Equal(t, "193050", part2(data), "Failed testing part 2")
}
