package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"unicode/utf8"
)

var (
	shortFlag = flag.Bool("short", false, "only print basenames")
	extFlag = flag.Bool("ext", false, "include extension in basename")
)

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) == 0 {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalln(err)
		}

		trimmed := strings.Trim(string(input), "\n")
		args = strings.Split(trimmed, "\n")
	}

	outChan := make(chan [2]string)
	for _, arg := range args {
		go func(name string) {
			outChan <- [2]string{name, Basename(name)}
		}(arg)
	}

	for range len(args) {
		if *shortFlag {
			out := <-outChan
			fmt.Println(out[1])
			continue
		}

		out := <-outChan
		fmt.Fprintf(os.Stdout, "%s => %s\n", out[0], out[1])
	}
}

func Basename(name string) string {
	name = removeBasePath(name)

	if !*extFlag {
		name = removePathExt(name)
	}

	return name
}

func removeBasePath(name string) string {
	for i := utf8.RuneCountInString(name)-1; i > 0; {
		r, s := utf8.DecodeRuneInString(name[i:])

		if r == '/' {
			return name[i+s:]
		}

		i -= s
	}

	return name
}

func removePathExt(name string) string {
	for i := utf8.RuneCountInString(name)-1; i > 0; {
		r, s := utf8.DecodeRuneInString(name[i:])

		if r == '.' {
			return name[:i]
		}

		i -= s
	}

	return name
}