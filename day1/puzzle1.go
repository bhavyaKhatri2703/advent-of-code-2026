package day1

import (
	"bufio"
	"cmp"
	"maps"
	"os"
	"slices"
	"strconv"
)

func Count(path string) (int, int) {
	file, _ := os.Open(path)

	mp := make(map[int]int)
	
	scanner := bufio.NewScanner(file)
	for scanner.Scan(){
		line := scanner.Text()
		num,_ := strconv.Atoi(line)
		mp[num]++
	}

	keys := slices.SortedFunc(maps.Keys(mp), func(a, b int) int {
		return cmp.Compare(mp[b], mp[a])
	})


	ans := keys[0] * keys[1] * keys[2]

	slices.Reverse(keys)
		
	ans1 := keys[0] * keys[1] * keys[2]

	return ans, ans1
}