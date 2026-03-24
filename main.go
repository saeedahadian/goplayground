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
	nFlag = flag.Bool("n", false, "omit trailing newline character")
	sFlag = flag.String("s", " ", "separator")
)

func main() {
	flag.Parse()
	replaceSFlagEscapes()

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

func replaceSFlagEscapes() {
	r := strings.NewReplacer("\\n", "\n")
	*sFlag = r.Replace(*sFlag)
}

func print(args []string, w io.Writer) {
	s := strings.Join(args, *sFlag)

	if !*nFlag {
		s += "\n"
	}

	fmt.Fprint(w, s)
}
