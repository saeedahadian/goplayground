package main

import (
	"io"
	"iter"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
)

func main() {
	urls := os.Args[1:]

	respChan := make(chan *http.Response)

	var wg sync.WaitGroup
	urlsIter := PrependHttpIfMissing(slices.Values(urls))
	FetchAll(urlsIter, &wg, respChan)
	close(respChan)

	for resp := range respChan {
		defer resp.Body.Close()
		io.Copy(os.Stdout, resp.Body)
	}

	wg.Wait()
}

func FetchAll(
	urls iter.Seq[string],
	wg *sync.WaitGroup,
	respChan chan *http.Response) {
	for url := range urls {
		wg.Go(func() {
			res, err := http.Get(url)
			if err != nil {
				log.Fatalln(err)
			}
			respChan <- res
		})
	}
}

func Fetch(url string) *http.Response {
	res, err := http.Get(url)
	if err != nil {
		log.Fatalf("Error while fetching %q: %s\n", url, err)
	}
	return res
}

func PrependHttpIfMissing(urls iter.Seq[string]) iter.Seq[string] {
	return func(yield func(string) bool) {
		for url := range urls {
			url = prependHttpIfMissing(url)
			if !yield(url) {
				return
			}
		}
	}
}

func prependHttpIfMissing(url string) string {
	if !strings.HasPrefix(url, "http://") {
		url = "http://" + url
	}

	return url
}
