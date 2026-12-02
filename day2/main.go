package main

import (
	"adventofcode/pkg/fileutil"
	"fmt"
	"log"
)

var waypoint = []string{"r", "o", "y", "g", "b", "v"}

func main() {
	inputdata, err := fileutil.ReadFile("input")
	if err != nil {
		log.Fatal("Failed to read file")
	}

	calc_distance(inputdata)
	data :=longestDistance(inputdata)
	calc_distance(string(data))
}

func calc_distance(inputdata string) int {
	distance := 0
	previous_char := waypoint[0]

	for _, char := range inputdata {
		current_char_str := string(char)

		previous_char_position := getIndex(previous_char)
		current_char_position := getIndex(current_char_str)
		if previous_char_position == -1 || current_char_position == -1 {
			continue
		}

		diff := findDistance(previous_char_position, current_char_position)

		distance += diff
		previous_char = current_char_str
	}

	fmt.Println(distance)
	return distance
}

func getIndex(target string) int {
	for i, val := range waypoint {
		if val == target {
			return i
		}
	}

	return -1
}

func findDistance(from int , to int )int {
	n := len(waypoint)

diff:= (( to-from%n)+n)%n
if diff == 0 {
			diff=n
		}
		return diff
}
func longestDistance(inputdata string) []rune {
	n := len(waypoint)
	counts := make(map[rune]int, n)
	totalRunes := 0

	for _, r := range []rune(inputdata) {
		if getIndex(string(r)) != -1 {
			counts[r]++
			totalRunes++
		}
	}

	currIdx := 0
	ordered := make([]rune, 0, totalRunes)

	for len(ordered) < totalRunes {
		nextIdx := -1
		if counts[rune(waypoint[currIdx][0])] > 0 {
			nextIdx = currIdx
		} else {
			for offset := 1; offset <= n; offset++ {
				candIdx := (currIdx - offset + n) % n
				if counts[rune(waypoint[candIdx][0])] > 0 {
					nextIdx = candIdx
					break
				}
			}
		}

		if nextIdx == -1 {
			break
		}

		chosen := rune(waypoint[nextIdx][0])
		currIdx = nextIdx
		counts[chosen]--
		ordered = append(ordered, chosen)
	}

	return ordered
}
