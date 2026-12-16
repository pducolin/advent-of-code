package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSet(t *testing.T) {
	testData := []struct {
		data     string
		at       point
		value    rune
		expected string
	}{
		{
			`abcd
efgh
ilmn
opqr`,
			point{1, 2},
			'8',
			`abcd
efgh
i8mn
opqr`,
		},
		{
			`abcd
efgh
ilmn
opqr`,
			point{0, 0},
			'2',
			`2bcd
efgh
ilmn
opqr`,
		},
		{
			`abcd
efgh
ilmn
opqr`,
			point{3, 3},
			'4',
			`abcd
efgh
ilmn
opq4`,
		},
	}

	for i, td := range testData {
		f := NewForest(strings.Split(td.data, "\n"))
		f.Set(td.at, td.value)
		assert.Equal(t, td.expected, f.String(), fmt.Sprintf("Failed test case %d", i+1))
	}
}

func TestGet(t *testing.T) {
	testData := []struct {
		data     string
		at       point
		expected rune
	}{
		{
			`abcd
efgh
ilmn
opqr`,
			point{2, 1},
			'g',
		},
		{
			`abcd
efgh
ilmn
opqr`,
			point{0, 0},
			'a',
		},
		{
			`abcd
efgh
ilmn
opqr`,
			point{3, 3},
			'r',
		},
	}

	for i, td := range testData {
		f := NewForest(strings.Split(td.data, "\n"))
		assert.Equal(t, td.expected, f.Get(td.at), fmt.Sprintf("Failed test case %d", i+1))
	}
}

func TestClone(t *testing.T) {
	f1 := NewForest([]string{
		"abcd",
		"efgh",
		"lmno",
		"pqrs",
	})
	f2 := f1.Clone()
	assert.Equal(t, f1.String(), f2.String())
	f1.Set(point{0, 0}, '1')
	assert.NotEqual(t, f1.String(), f2.String())
}
