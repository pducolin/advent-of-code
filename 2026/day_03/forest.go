package main

import (
	"fmt"
	"strings"
)

type point struct {
	x int
	y int
}

type forest struct {
	data   []string
	height int
	width  int
}

func NewForest(data []string) *forest {
	return &forest{
		data:   data,
		height: len(data),
		width:  len(data[0]),
	}
}

func (f *forest) IsTree(p point) bool {
	return f.data[p.y][p.x] == '#'
}

func (f *forest) Width() int {
	return f.width
}

func (f *forest) Height() int {
	return f.height
}

func (f *forest) Contains(p point) bool {
	return p.x >= 0 &&
		p.x < f.width &&
		p.y >= 0 &&
		p.y < f.height
}

func (f *forest) IsSquare(corners []point) bool {
	for _, corner := range corners {
		if !f.Contains(corner) {
			return false
		}
		if !f.IsTree(corner) {
			return false
		}
	}
	return true
}

func (f *forest) CountSquares() int {
	count := 0
	for y := range f.height {
		for x := range f.width {
			from := point{x, y}
			if !f.IsTree(from) {
				continue
			}
			max_width := f.width - x
			max_height := f.height - y
			max_size := min(max_height, max_width)
			for size := range max_size - 1 {
				corners := []point{
					from,
					point{from.x + size + 1, from.y},
					point{from.x + size + 1, from.y + size + 1},
					point{from.x, from.y + size + 1},
				}
				if f.IsSquare(corners) {
					count++
				}
			}
		}
	}
	return count
}

func (f *forest) CountSquaresWithRotations() int {
	count := 0
	for y := range f.height {
		for x := range f.width {
			from := point{x, y}
			if !f.IsTree(from) {
				continue
			}
			fmt.Printf("Tree at {%#v}\n", from)
			max_size := min(f.height, f.width)
			for i := range max_size {
				dist := i + 1
				for j := range dist {
					corners := []point{
						from,                                 //00		dist = 2, i = 1
						{from.x + dist - j, from.y + j},      // 				11
						{from.x + dist - 2*j, from.y + dist}, //				01
						{from.x - j, from.y + dist - j},      //
					}
					fmt.Printf("dist %d, j %d, corners {%#v}\n", dist, j, corners)
					if f.IsSquare(corners) {
						count++
					}
				}
			}
		}
	}
	return count
}

func (f *forest) String() string {
	return strings.Join(f.data, "\n")
}

func (f *forest) Set(at point, value rune) {
	var b strings.Builder
	b.WriteString(f.data[at.y][0:at.x])
	b.WriteRune(value)
	b.WriteString(f.data[at.y][at.x+1:])
	f.data[at.y] = b.String()
}

func (f *forest) Get(at point) rune {
	return rune(f.data[at.y][at.x])
}

func (f *forest) Clone() *forest {
	clonedData := make([]string, f.height)
	for i := range f.height {
		clonedData[i] = strings.Clone(f.data[i])
	}
	return NewForest(clonedData)
}
