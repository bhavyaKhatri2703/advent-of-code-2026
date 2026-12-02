package day2

import (
	"os"
	"strings"
)

func Add(input string) (int,int) {
	data, _ := os.ReadFile(input)
	s := strings.TrimSpace(string(data))

	mp := map[byte]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	ans := (mp[s[0]] - mp['r'] + 5) % 6 + 1

	for i := 1; i < len(s); i++ {
		steps := (mp[s[i]] - mp[s[i-1]] + 5) % 6 + 1
		ans += steps
	}

	countmp := make(map[byte]int)

	for i := 0; i < len(s); i++ {
		countmp[s[i]]++
	}

	s1 := ""
	
	for _, c := range []byte{'r', 'v', 'b', 'g', 'y', 'o'} {
		s1 += strings.Repeat(string(c), countmp[c])
	}
	
	ans1 := (mp[s1[0]] - mp['r'] + 5) % 6 + 1

	for i := 1; i < len(s1); i++ {
		steps := (mp[s1[i]] - mp[s1[i-1]] + 5) % 6 + 1
		ans1 += steps
	}
	
	return ans, ans1
}

