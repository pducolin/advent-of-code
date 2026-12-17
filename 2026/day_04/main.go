package main

import (
	_ "embed"
	"flag"
	"fmt"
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

func part1(data string) int {
	var count int
	for _, barcode := range strings.Split(data, "\n") {
		count += minInstructions(barcode)
	}
	return count
}

func part2(data string) int {
	return minInstructions(strings.Join(strings.Split(data, "\n"), ""))
}

func minInstructions(b string) int {
	for i := 1; i < len(b); i++ {
		var err error
		chunks := splitChunks(b, i)
		metaChunk := chunks[0]
		for _, chunk := range chunks {
			metaChunk, err = mergeChunks(chunk, metaChunk)
			if err != nil {
				// found not matching chunk
				break
			}
		}
		if err == nil {
			return i
		}
	}
	return len(b)
}

func mergeChunks(a string, b string) (string, error) {
	if len(a) != len(b) {
		return "", fmt.Errorf("unmatching length")
	}
	mergedChunk := []rune{}
	for i, aRune := range a {
		mergedRune, err := mergeRunes(aRune, rune(b[i]))
		if err != nil {
			return "", err
		}
		mergedChunk = append(mergedChunk, mergedRune)
	}
	return string(mergedChunk), nil
}

func mergeRunes(a rune, b rune) (rune, error) {
	if !areRunesEqual(a, b) {
		return 'X', fmt.Errorf("not matching runes")
	}
	if a == b || b == '?' {
		return a, nil
	}
	return b, nil
}

func areRunesEqual(a rune, b rune) bool {
	return a == b || a == '?' || b == '?'
}

func splitChunks(s string, chunkSize int) []string {
	chunks := []string{}
	runes := []rune(s)

	for i := 0; i < len(runes); i += chunkSize {
		currentChunkEnd := min(i+chunkSize, len(runes))
		chunk := string(runes[i:currentChunkEnd])
		if len(chunk) < chunkSize {
			chunk = fmt.Sprintf("%s%s", chunk, strings.Repeat("?", chunkSize-len(chunk)))
		}
		chunks = append(chunks, chunk)
	}
	return chunks
}
