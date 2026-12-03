package main

import (
	"adventofcode/pkg/fileutil"
	"strings"
	"fmt"
)

const tree = "#"
type point struct {
	r, c int
}
func main() {
	inputData, _ := fileutil.ReadFile("input")
	lines := strings.Split( strings.TrimRight(inputData, "\n"), "\n")

	grid := make([][]string, len(lines))
	for i, r:= range lines{
	grid[i]= strings.Split(r, "")

	}
var trees []point
	for i, r := range lines {
			grid[i] = strings.Split(r, "")
			for j, ch := range grid[i] {
				if ch == tree {
					trees = append(trees, point{r: i, c: j})
				}
			}
		}
	totalTree:=0
	diognalTree:=0
	length := len(grid)
	for i:= 0; i<len(grid); i++{
		for j:=0; j<(len(grid)); j++{
				current :=grid[i][j]
				if current!=tree{

					continue}
				for k:=j+1; k<length; k++{
					bottomIdx:=i + (k - j)
					if bottomIdx>=len(grid){
						continue
					}
					if grid[i][k] == tree &&
										grid[bottomIdx][j] == tree &&
										grid[bottomIdx][k] == tree {
						totalTree++
						fmt.Println(tree)
					}

				}
		}
	}
	for _, a := range trees {
			for _, b := range trees {
				if a == b {
					continue
				}

				dr := b.r - a.r
				dc := b.c - a.c

				cRow, cCol := a.r-dc, a.c+dr
				dRow, dCol := b.r-dc, b.c+dr

				if cRow < 0 || cRow >= len(grid) || dRow < 0 || dRow >= len(grid) {
					continue
				}
				if cCol < 0 || cCol >= len(grid[cRow]) || dCol < 0 || dCol >= len(grid[dRow]) {
					continue
				}

				if grid[cRow][cCol] == tree && grid[dRow][dCol] == tree {
					diognalTree++
				}
			}
		}

		fmt.Println(totalTree)
		fmt.Println(diognalTree / 4)
}
