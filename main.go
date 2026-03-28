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
	"time"
)

var (
	shortFlag = flag.Bool("short", false, "show short response")
	timeoutFlag = flag.Duration("timeout", 5*time.Second, "timeout of the fetch requests")
)

var httpMatcher = regexp.MustCompile(`^http(s)?.+`)

func main() {
	flag.Parse()

	urls := flag.Args()

	if len(urls) == 0 {
		urls = readUrlsFromStdin()
	}

	respChan := make(chan string)
	for _, url := range urls {
		go fetch(url, respChan)
	}

	for range len(urls) {
		fmt.Println(<-respChan)
	}
}

func readUrlsFromStdin() []string {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}
	return strings.Split(string(input), "\n")
}

func fetch(url string, respChan chan string) {
	url = strings.ReplaceAll(url, "localhost", "127.0.0.1")

	if !httpMatcher.MatchString(url) {
		url = "https://" + url
	}

	start := time.Now()

	http.DefaultClient.Timeout = *timeoutFlag
	resp, err := http.Get(url)
	duration := time.Since(start)
	if err != nil {
		respChan <- err.Error()
		return
	}

	respChan <- format(duration, resp)
}

func format(t time.Duration, resp *http.Response) string {
	defer resp.Body.Close()
	if *shortFlag {
		size, err := io.Copy(io.Discard, resp.Body)
		if err != nil {
			return err.Error()
		}

		return fmt.Sprintf("%s\t%d bytes\t%dms elapsed\t%s", resp.Status, size, t.Milliseconds(), resp.Request.URL)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
	}

	return string(body)
}
