package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	httpPattern = regexp.MustCompile("^http(s)?://.*")
)

func main() {
	start := time.Now()

	urls := os.Args[1:]

	if len(urls) == 0 {
		FetchFromStdin()
		PrintElapsedTimeSince(start)
		return
	}

	FetchFromCmdArgs()
	PrintElapsedTimeSince(start)
}

func FetchFromStdin() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}

	urls := strings.Split(string(input), "\n")
	for _, url := range urls {
		FetchAndPrint(url)
	}
}

func FetchFromCmdArgs() {
	urls := os.Args[1:]

	for _, url := range urls {
		FetchAndPrint(url)
	}
}

func PrependHttpIfMissing(url string) string {
	if !httpPattern.MatchString(url) {
		return "http://" + url
	}

	return url
}

func FetchAndPrint(url string) {
	res := Fetch(url)
	Print(res)
}

func Fetch(url string) *http.Response {
	url = PrependHttpIfMissing(url)
	res, err := http.Get(url)
	if err != nil {
		log.Fatalln(err)
	}
	return res
}

func Print(res *http.Response) {
	defer res.Body.Close()
	io.Copy(os.Stdout, res.Body)
}

func PrintElapsedTimeSince(since time.Time) {
	fmt.Printf("\n%f seconds elapsed!\n", time.Since(since).Seconds())
}