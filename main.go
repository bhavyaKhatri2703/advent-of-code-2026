package main

import (
	"aoc/day1"
	"aoc/day2"
)

func main(){
	ans, ans1 := day1.Count("day1/input1.txt")
	println(ans)
	println(ans1)

	ans,ans1 = day2.Add("day2/input.txt")
	println(ans)
	println(ans1)
}