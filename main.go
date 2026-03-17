package main

import (
	"io"
	"iter"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

func main() {
	urls := os.Args[1:]

	if len(urls) == 0 {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalln(err)
		}

		urls := strings.Split(string(input), "\n")

		GoFetchAll(urls)
		return
	}

	GoFetchAll(urls)
}

func PrintResponses(responses iter.Seq[*http.Response]) {
	for response := range responses {
		response.Write(os.Stdout)
	}
}

func PrintResponse(response *http.Response) {
	response.Write(os.Stdout)
}

func GoFetchAll(urls []string) {
	var wg sync.WaitGroup
	for _, url := range urls {
		wg.Go(func() {
			FetchAndPrintResponse(url)
		})
	}
	wg.Wait()
}

func FetchAll(urls iter.Seq[string]) iter.Seq[*http.Response] {
	return func(yield func(*http.Response) bool) {
		for url := range urls {
			if !yield(Fetch(url)) {
				return
			}
		}
	}
}

func FetchAndPrintResponse(url string) {
	res := Fetch(url)
	PrintResponse(res)
}

func Fetch(url string) *http.Response {
	res, err := http.Get(url)
	if err != nil {
		log.Fatalln(err)
	}
	return res
}
