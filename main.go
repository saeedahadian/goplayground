package main

import (
	"fmt"
	"io"
	"iter"
	"log"
	"os"
	"slices"
	"strings"
	"unicode"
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
	var s string

	count := 0
	for i := len(num)-1; i >= 0; i-- {
		r := rune(num[i])

		if !unicode.IsDigit(r) || !utf8.ValidRune(r) {
			fmt.Printf("Number %q has invalid digits.\n", num)
			return ""
		}

		s = string(r) + s

		if count == 2 && i != 0 {
			s = "," + s
			count = -1
		}

		count++
	}
	
	return s
}
