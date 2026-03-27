package strutil

import (
	"iter"
	"log"
	"strconv"
)

func MapStrings[T any](iter iter.Seq[string], fn func(string) T) []T {
	var out []T
	for s := range iter {
		out = append(out, fn(s))
	}
	return out
}

func AtoF(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		log.Fatalln(err)
	}
	return f
}
