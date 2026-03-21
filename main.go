package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

var mu sync.Mutex
var count = 0

func main() {
	http.HandleFunc("/", logAndHandle)
	http.HandleFunc("/count", countHandler)
	log.Fatal(http.ListenAndServe(":8000", nil))
}

func logAndHandle(httpRes http.ResponseWriter, req *http.Request) {
	fmt.Printf("[REQ]\t%s\t%s %s\n", time.Now().Format(time.DateTime), req.Method, req.URL)
	handler(httpRes, req)
}

func handler(w http.ResponseWriter, req *http.Request) {
	mu.Lock()
	count++
	mu.Unlock()

	_, err := fmt.Fprintf(w, "URL.Path = %q\n", req.URL.Path)
	if err != nil {
		log.Fatalln(err)
	}
}

func countHandler(w http.ResponseWriter, req *http.Request) {
	mu.Lock()
	fmt.Fprintf(w, "Requests count so far: %d\n", count)
	mu.Unlock()
}