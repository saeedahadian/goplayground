package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"os"
)

type ImageKind string

const (
	JPEG ImageKind = "jpeg"
	PNG  ImageKind = "png"
	GIF  ImageKind = "gif"
)

var (
	oFlag = flag.String("o", "jpeg", "output format to convert")
)

var (
	UnsupportedImageTypeErr = func(imageType string) error {
		msg := fmt.Sprintf("Unsupported Image Type: %q", imageType)
		return errors.New(msg)
	}
)

func main() {
	flag.Parse()

	img := Decode(os.Stdin)
	Encode(os.Stdout, img)
}

func Decode(in io.Reader) image.Image {
	img, _, err := image.Decode(in)
	if err != nil {
		log.Fatalln(err)
	}

	return img
}

func Encode(out io.Writer, m image.Image) {
	switch k := ImageKind(*oFlag); k {
	case JPEG:
		jpeg.Encode(out, m, nil)
	case PNG:
		png.Encode(out, m)
	case GIF:
		gif.Encode(out, m, nil)
	default:
		log.Fatalln(UnsupportedImageTypeErr(string(k)))
	}
}
