package main

import (
	"fmt"
	"io"
	"iter"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalln(err)
		}

		args = strings.Split(string(input), "\n")
	}

	PrintIter(os.Stdout, ToComma(slices.Values(args)))
}

func PrintIter(w io.Writer, stringIter iter.Seq[string]) {
	for s := range stringIter {
		fmt.Fprintln(w, s)
	}
}

func ToComma(numIter iter.Seq[string]) iter.Seq[string] {
	return func(yield func(string) bool) {
		for num := range numIter {
			if !yield(Comma(num)) {
				return
			}
		}
	}
}

func Comma(s string) string {
	n := len(s)

	if n <= 3 {
		return s
	}

	return Comma(s[:n-3]) + "," + s[n-3:]
}
