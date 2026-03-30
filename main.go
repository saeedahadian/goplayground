package main

import (
	"os"
)

func main() {
	args := os.Args[1:]

	if AreAnagrams(args...) {
		return
	}

	os.Exit(1)
}

func AreAnagrams(values ...string) bool {
	lc := make(map[rune]int)
	n := len(values[0])

	for _, v := range values[0] {
		lc[v] += 1
	}

	for _, value := range values[1:] {
		if len(value) != n {
			return false
		}

		for _, v := range value {
			_, exists := lc[v]

			if !exists {
				return false
			}
		}
	}

	return true
}
