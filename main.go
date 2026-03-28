package main

import (
	"fmt"
	"math"
)

var pc [256]byte

func main() {
	for i := range pc {
		fmt.Printf("%d: %d\n", i, pc[i])
	}
}

func PopCount(value uint64) int {
	return 0
}

func init() {
	for j := range pc {
		i := j
		var count byte = 0

		for {
			if i < 1 {
				break
			}

			p, _ := highestPowerOf2(i)
			i -= int(math.Pow(2, float64(p)))
			count++

			if i == 1 {
				count++
				break
			}
		}
		
		pc[j] = count
	}
}

func highestPowerOf2(n int) (int, bool) {
	if n == 0 {
		return -1, true
	}

	for i := 0; i <= n; i++ {
		p := int(math.Pow(2, float64(i)))

		if p == n {
			return i, true
		}

		if p > n {
			return i-1, true
		}
	}

	return -1, false
}
