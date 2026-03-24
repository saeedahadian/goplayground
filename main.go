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

	if flag.NArg() == 0 {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalln(err)
		}

		args := strings.Split(string(input), "\n")
		print(args, os.Stdout)
		return
	}

	print(flag.Args(), os.Stdout)
}

func initFlags() {
	flag.BoolVar(&nFlag, "n", false, "omit the trailing newline character")
	flag.StringVar(&sFlag, "s", " ", "string to use to separate output")
	flag.Parse()

	replaceSFlagEscapes()
}

func replaceSFlagEscapes() {
	r := strings.NewReplacer("\\n", "\n")
	sFlag = r.Replace(sFlag)
}

func print(args []string, w io.Writer) {
	s := strings.Join(args, sFlag)

	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}

	if nFlag {
		for strings.HasSuffix(s, "\n") {
			s = strings.TrimSuffix(s, "\n")
		}
	}

	fmt.Fprint(w, s)
}
