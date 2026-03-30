package main

import (
	"bytes"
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
	var buf bytes.Buffer
	n := len(s)

	dot := strings.LastIndex(s, ".")

	var decPart string
	if dot >= 0 {
		decPart = s[dot:]
		s = s[:dot]
		n = dot
	}

	for i, v := range s {
		if i == 0 && IsSign(v) {
			buf.WriteRune(v)
			i--
			continue
		}

		if (n-i)%3 == 0 && i > 0 {
			buf.WriteByte(',')
		}

		buf.WriteRune(v)
	}

	buf.WriteString(decPart)
	return buf.String()
}

func IsSign(r rune) bool {
	return r == '+' || r == '-'
}
