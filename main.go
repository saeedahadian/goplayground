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
	shortFlag = flag.Bool("short", false, "only print basenames")
	extFlag   = flag.Bool("ext", false, "include extension in basename")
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
	slash := strings.LastIndex(name, "/")
	name = name[slash+1:]

	dot := strings.LastIndex(name, ".")
	if !*extFlag && dot >= 0 {
		name = name[:dot]
	}

	return name
}
