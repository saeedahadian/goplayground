package main

import (
	"crypto/sha256"
	"crypto/sha512"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

var (
	flag384 = flag.Bool("384", false, "Print SHA384 instead.")
	flag512 = flag.Bool("512", false, "Print SHA512 instead.")
	Xflag = flag.Bool("X", false, "Print hex capital values")
)

func main() {
	flag.Parse()

	if *flag384 && *flag512 {
		log.Fatalln("Only one of -384 or -512 flags should be provided.")
	}

	args := flag.Args()

	if len(args) == 0 {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalln(err)
		}
	
		args = strings.Fields(string(input))
	}

	fmtStr := "%x\n"
	if *Xflag {
		fmtStr = "%X\n"
	}

	for _, arg := range args {
		switch {
		case *flag384:
			sum := sha512.Sum384([]byte(arg))
			fmt.Printf(fmtStr, sum)
		case *flag512:
			sum := sha512.Sum512([]byte(arg))
			fmt.Printf(fmtStr, sum)
		default:
			sum := sha256.Sum256([]byte(arg))
			fmt.Printf(fmtStr, sum)
		}
	}
}
