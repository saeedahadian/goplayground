package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	urls := os.Args[1:]

	for _, url := range urls {
		url = PrependHttpIfMissing(url)
		res := Fetch(url)
		Print(res)
	}
}

func PrependHttpIfMissing(url string) string {
	if !strings.HasPrefix(url, "http://") {
		return "http://" + url
	}

	return url
}

func Fetch(url string) *http.Response {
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