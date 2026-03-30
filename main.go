package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

var (
	sepFlag = flag.String("sep", " ", `separator, default: a single space (" ")`)
)

func main() {
	flag.Parse()

	args := flag.Args()

	if len(args) == 0 {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalln(err)
		}

		args = strings.Fields(string(input))
	}

	*sepFlag = strings.ReplaceAll(*sepFlag, `\n`, "\n")

	s := IntsToString(*sepFlag, args...)
	fmt.Println(s)
}

func IntsToString(sep string, values ...string) string {
	var s string
	for i, v := range values {
		if i != 0 {
			s += sep
		}

		s += Comma(v)
	}
	return s
}

func Comma(s string) string {
	n := len(s)

	if n <= 3 {
		return s
	}

	return Comma(s[:n-3]) + "," + s[n-3:]
}
