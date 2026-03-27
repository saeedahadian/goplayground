// This is a simple executable that converts PNG images to JPEG images.
package main

import (
	"image"
	"image/jpeg"
	_ "image/png"
	"log"
	"os"
)

func main() {
	i, _, err := image.Decode(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}

	toJPEG(i)
}

func toJPEG(i image.Image) {
	if err := jpeg.Encode(os.Stdout, i, nil); err != nil {
		log.Fatalln(err)
	}
}
