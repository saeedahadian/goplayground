package main

import (
	"fmt"
	"math/rand/v2"
)

type coinflipResult int

const (
	heads = iota
	tails
	edge
)

func main() {
	switch coinflip() {
	case heads:
		fmt.Println("heads!")
	case tails:
		fmt.Println("tails!")
	default:
		fmt.Println("landed on edge!")
	}
}

func coinflip() coinflipResult {
	n := rand.IntN(100)

	switch n % 3 {
	case 0:
		return heads
	case 1:
		return tails
	default:
		return edge
	}
}
