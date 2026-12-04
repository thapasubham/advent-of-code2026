package main

import (
	"adventofcode/pkg/fileutil"
	"fmt"
	"strings"
)

func minInstructions(barcode string) int {
	n := len(barcode)
	for k := 1; k <= n; k++ {
		pattern := make([]byte, k)
		valid := true

		for idx := range n {
			ch := barcode[idx]
			if ch == '?' {
				continue
			}

			slot := idx % k
			if pattern[slot] == 0 {
				pattern[slot] = ch
			} else if pattern[slot] != ch {
				valid = false
				break
			}
		}

		if valid {
			return k
		}
	}
	return n
}

func main() {
	inputData, _ := fileutil.ReadFile("input")

	lines := strings.Split(strings.TrimSpace(inputData), "\n")
	part1Total := 0

	for _, line := range lines {
		barcode := strings.TrimSpace(line)
		if barcode == "" {
			continue
		}
		part1Total += minInstructions(barcode)
	}

	fmt.Println(part1Total)
	part2 := strings.Join(lines, "")
	fmt.Println(minInstructions(part2))
}
