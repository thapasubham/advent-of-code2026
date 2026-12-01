package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	dataCount := make(map[int]int)
	file, err := os.ReadFile("input")
	if err != nil {
		log.Fatal("Failed to open file", err)
	}

	file_data := string(file)
	datas := strings.Split(file_data, "\n")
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
