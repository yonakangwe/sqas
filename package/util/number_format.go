package util

import "strconv"

func NumberFormat(n int32) {
	in := strconv.FormatInt(int64(n), 10)
	out := ""

	for i, v := range in {
		if i != 0 && (len(in)-i)%3 == 0 {
			out += ","
		}
		out += string(v)
	}
}
