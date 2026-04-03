package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) > 2 {
		log.Fatalln("only 2 inputs should be provided")
	}

	var sums [2][32]byte

	for i, arg := range args {
		sums[i] = sha256.Sum256([]byte(arg))
	}

	fmt.Println(diffCount(sums[0], sums[1]))
}

func diffCount(x, y [32]byte) int {
	count := 0
	for i := range 32 {
		xBits := fmt.Sprintf("%08b", x[i])
		yBits := fmt.Sprintf("%08b", y[i])

		for i := range 8 {
			if xBits[i] != yBits[i] {
				fmt.Printf("Different! => x: %s, y: %s\n", xBits, yBits)
				count++
			}
		}
	}
	return count
}
