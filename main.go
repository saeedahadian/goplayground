package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	inLines, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}

	lines := strings.FieldsFunc(string(inLines), newlinesField)

	for _, l := range dedup(lines) {
		fmt.Println(l)
	}
}

func newlinesField(r rune) bool {
	return r == '\n'
}

func dedup(lines []string) []string {
	ul := make(map[string]struct{}, len(lines))
	uniqueLines := make([]string, 0, len(lines))

	for _, l := range lines {
		_, ok := ul[l]

		if !ok {
			uniqueLines = append(uniqueLines, l)
			ul[l] = struct{}{}
		}
	}

	return uniqueLines
}
