package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	httpPattern = regexp.MustCompile("^http(s)?://.*")
)

type FetchResponse struct {
	Res     *http.Response
	Elapsed time.Duration
	Size    int64
}

func NewFetchResponse(res *http.Response, elapsed time.Duration) *FetchResponse {
	return &FetchResponse{
		Res:     res,
		Elapsed: elapsed,
		Size:    res.ContentLength,
	}
}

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
	// for _, url := range urls {
	// 	FetchAndPrint(url)
	// }
	FetchAllAndPrint(urls)
}

func FetchFromCmdArgs() {
	urls := os.Args[1:]

	// for _, url := range urls {
	// 	FetchAndPrint(url)
	// }
	FetchAllAndPrint(urls)
}

func PrependHttpIfMissing(url string) string {
	if !httpPattern.MatchString(url) {
		return "http://" + url
	}

	return url
}

func FetchAllAndPrint(urls []string) {
	respChan := make(chan *FetchResponse)
	go FetchAll(urls, respChan)
	PrintFetchRes(respChan)
}

func FetchAndPrint(url string) {
	res := Fetch(url)
	Print(res)
}

func FetchAll(urls []string, respChan chan *FetchResponse) {
	var wg sync.WaitGroup
	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			start := time.Now()
			res := Fetch(url)
			respChan <- NewFetchResponse(res, time.Since(start))
		}(url)
	}
	wg.Wait()
	close(respChan)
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

func PrintFetchRes(respChan chan *FetchResponse) {
	for res := range respChan {
		header := fmt.Sprintf("\nURL: %s\tElapsed Time:%d\tSize:%d\n", res.Res.Request.URL, res.Elapsed, res.Size)
		PrintNDash(len([]rune(header)))
		fmt.Print(header)
	}
}

func PrintNDash(n int) {
	for range n {
		fmt.Print("-")
	}
}

func PrintElapsedTimeSince(since time.Time) {
	fmt.Printf("\n%f seconds elapsed!\n", time.Since(since).Seconds())
}
