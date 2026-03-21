package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}

	f, err := os.Create("fetchall_out.txt")
	if err != nil {
		log.Fatalln(err)
	}

	urls := strings.Split(string(input), "\n")
	respChan := make(chan string)
	for _, url := range urls {
		go Fetch(url, respChan)
	}

	for range len(urls) {
		fmt.Fprint(f, <-respChan)
	}
}

func Fetch(url string, respChan chan string) {
	start := time.Now()
	res, err := http.Get(url)
	elapsed := time.Since(start)
	if err != nil {
		respChan <- fmt.Sprintf("FAILED %dms %s\n", elapsed.Milliseconds(), url)
		return
	}

	defer res.Body.Close()
	size, err := io.Copy(io.Discard, res.Body)
	if err != nil {
		respChan <- fmt.Sprintf("FAILED %dms %s\n", elapsed.Milliseconds(), url)
		return
	}

	respChan <- fmt.Sprintf("%dms %d %s\n", elapsed.Milliseconds(), size, url)
}
