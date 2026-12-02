package main

import (
	"adventofcode/pkg/fileutil"
	"cmp"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func main() {
	dataCount := make(map[int]int)
	datas, err := readLines("input")
	if err != nil {
		log.Fatal("Failed to open file", err)
	}

	for _, value := range datas {
		if value == "" {
			break
		}
		data, _ := strconv.Atoi(value)
		dataCount[data] = dataCount[data] + 1
	}

	byFrequency := slices.SortedFunc(maps.Keys(dataCount), func(a, b int) int {
		return cmp.Compare(dataCount[a], dataCount[b])
	})
	fmt.Println(byFrequency)
	length := len(byFrequency)
	fmt.Println(byFrequency[length-1] * byFrequency[length-2] * byFrequency[length-3])

	fmt.Println(byFrequency[0] * byFrequency[1] * byFrequency[2])

}

func readLines(path string) ([]string, error) {
	data, err := fileutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(data, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}
