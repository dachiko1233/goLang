package stringsutil

import "strconv"

func RepeatN(text string, n int) string {
	result := ""

	for i := 0; i < n; i++ {
		result += text
	}

	return result
}

func CountDown(n int) string {
	result := ""

	for i := n; i > 0; i-- {
		result += strconv.Itoa(i) + ""
	}

	result += "Go!"

	return result
}
