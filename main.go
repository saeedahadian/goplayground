package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
)

var (
	shortFlag = flag.Bool("short", false, "show short response")
)

var httpMatcher = regexp.MustCompile(`^http(s)?.+`)

func main() {
	flag.Parse()

	urls := flag.Args()

	if len(urls) == 0 {
		urls = readUrlsFromStdin()
	}

	respChan := make(chan *http.Response)
	for _, url := range urls {
		go fetch(url, respChan)
	}

	for range len(urls) {
		resp := <-respChan
		print(os.Stdout, resp)
	}
}

func readUrlsFromStdin() []string {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}
	return strings.Split(string(input), "\n")
}

func fetch(url string, respChan chan *http.Response) {
	url = strings.ReplaceAll(url, "localhost", "127.0.0.1")

	if !httpMatcher.MatchString(url) {
		url = "https://" + url
	}

	resp, err := http.Get(url)
	if err != nil {
		log.Println(err)
		return
	}
	respChan <- resp
}

func print(w io.Writer, resp *http.Response) {
	defer resp.Body.Close()
	if *shortFlag {
		size, err := io.Copy(io.Discard, resp.Body)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Fprintf(w, "%s\t%d\t%s\n", resp.Status, size, resp.Request.URL)
	}

	_, err := io.Copy(w, resp.Body)
	if err != nil {
		fmt.Println(err)
	}
}
