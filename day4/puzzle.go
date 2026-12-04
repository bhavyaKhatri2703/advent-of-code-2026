package day4

import (
	"bufio"
	"os"
	"strings"
)

func minPattern(arr []string) int {
	len := len(arr)

	for i := 1; i <= len; i++ {
		jloop := true

		for j := 0; j < i; j++ {
			base := "?"
			kloop := true

			for k := j; k < len; k = k + i {
				if arr[k] == "?" {
					continue
				}

				if base == "?" {
					base = arr[k]
					continue
				}

				if arr[k] != base {
					kloop = false
					break
				}
			}

			if kloop == false {
				jloop = false
				break
			}
		}

		if jloop == true {
			return i
		}
	}

	return len
}

func Sol(path string) (int, int) {
	file, _ := os.Open(path)

	scanner := bufio.NewScanner(file)

	count := 0
	str := ""

	for scanner.Scan() {
		line := scanner.Text()
		arr := strings.Split(line, "")
		count += minPattern(arr)
		str += strings.TrimSpace(line)
	}

	arr := strings.Split(str, "")

	return count, minPattern(arr)
}