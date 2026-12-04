package day3

import (
	"bufio"
	"os"
	"strings"
)

func Sol(path string) int {
	file, _ := os.Open(path)

	scanner := bufio.NewScanner(file)

	var grid [][]string

	for scanner.Scan(){
		line := scanner.Text()
		slice := strings.Split(line, "")
		grid = append(grid, slice)
	}

	r := len(grid)
	c := len(grid[0])

	ans := 0
	
	for i:=0 ; i<r ;i++{
		for j:=0 ; j<c; j++{
			if grid[i][j] == "#"{
				for k:=1 ; k<min(r-i,c-j) ;k++{
					if grid[i][j] == grid[i+k][j+k] && grid[i][j] == grid[i][j+k] && grid[i][j] == grid[i+k][j]{
						ans++;
					}
				}
			}
		}
	}
	
	return ans
}

// 0,r-1
// 0,c-1
// 
// #->i,j
// 
// k = 1..min(r-i,c-i)
// 	i,j = i+k,j+k = i+k,j = i,j+k


// 3,3  4,5
// i+