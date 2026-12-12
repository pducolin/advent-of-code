package main

type runeBuffer struct {
	buffer  []rune
	size    int
	current int
	count   int
	indexes map[rune]int
}

func NewRuneBuffer(size int) *runeBuffer {
	return &runeBuffer{
		buffer:  make([]rune, size),
		size:    size,
		count:   0,
		indexes: map[rune]int{},
	}
}

func (rb *runeBuffer) Add(value rune) {
	rb.buffer[rb.count] = value
	rb.indexes[value] = rb.count
	rb.count++
}

func (rb *runeBuffer) Distance(from rune, to rune) int {
	d := rb.indexes[to] - rb.indexes[from]
	if d > 0 {
		return d
	}
	return d + rb.count
}
