package main

import "unicode/utf8"

func main() {
}

func Comma(num string) string {
	var cnum string

	count := 0
	for i := utf8.RuneCountInString(num); i > 0; {
		r, s := utf8.DecodeLastRuneInString(num[:i])

		cnum = string(r) + cnum

		if count == 2 && i != 1 {
			cnum = "," + cnum
			count = -1
		}

		count++
		i -= s
	}

	return cnum
}
