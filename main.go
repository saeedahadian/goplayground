package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
)

var palette = []color.Color{color.White, color.Black}

const (
	whiteIndex = iota
	blackIndex
)

const defaultSize = 200

var mu sync.Mutex
var count atomic.Int64

func main() {
	http.HandleFunc("GET /", handler)

	port := 8000
	fmt.Printf("Starting server on port %d...\n", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}

func handler(w http.ResponseWriter, r *http.Request) {
	count.Add(1)
	fmt.Printf("[REQ]\t%s %s\n", r.Method, r.URL)

	sm := http.NewServeMux()
	sm.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "URL.Path = %q\n", r.URL.Path)
	})
	sm.HandleFunc("GET /count", countHandler)
	sm.HandleFunc("GET /sine", sineHandler)

	sm.ServeHTTP(w, r)
}

func sineHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		log.Fatalln(err)
	}

	size := extractSize(r)
	drawSine(size, w)
}

func countHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "count: %d\n", count.Load())
}

func extractSize(r *http.Request) int {
	sizeValue := r.FormValue("size")
	if sizeValue != "" {
		size, err := strconv.Atoi(sizeValue)
		if err != nil {
			log.Fatalln(err)
		}

		return size
	}

	return defaultSize
}

func drawSine(size int, w io.Writer) error {
	if size%2 != 0 {
		msg := fmt.Sprintf("Size must be an even number. %d isn't.", size)
		return errors.New(msg)
	}

	rect := image.Rect(-size/2, -size/2, size/2, size/2)
	p := image.NewPaletted(rect, palette)

	for x := -size / 2; x <= size/2; x++ {
		y := math.Sin(float64(x))
		p.SetColorIndex(x, int(y*100), blackIndex)
	}

	if err := jpeg.Encode(w, p, nil); err != nil {
		return err
	}

	return nil
}
