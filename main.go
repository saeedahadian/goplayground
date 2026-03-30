package main

import (
	"fmt"
	"io"
	"iter"
	"log"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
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
