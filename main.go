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
	nFlag bool
	sFlag string
)

func main() {
	initFlags()

	fmt.Printf("True? %q\n", "\\n")

	if flag.NArg() == 0 {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalln(err)
		}

		args := strings.Split(string(input), "\n")
		print(args, io.Discard)
		return
	}

	args := os.Args[flag.NFlag()+1:]
	print(args, os.Stdout)
}

func initFlags() {
	flag.BoolVar(&nFlag, "n", false, "omit the trailing newline character")
	flag.Func("s", "string to use to separate output", func(s string) error {
		r := strings.NewReplacer("\\n", "\n", "\\t", "\t")
		fmt.Println("\\n" == s)
		fmt.Printf("Before %q\n", s)
		r.Replace(s)
		fmt.Printf("After %q\n", s)
		sFlag = s
		return nil
	})

	flag.Parse()
}

func print(args []string, w io.Writer) {
	s := strings.Join(args, sFlag)

	if nFlag {
		for strings.HasSuffix(s, "\n") {
			strings.TrimSuffix(s, "\n")
		}
	}

	fmt.Fprint(w, s)
}
