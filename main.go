package main

import "fmt"

func main() {
}

func remove(slice []int, i int) ([]int, error) {
	if i > len(slice)-1 {
		return []int{}, fmt.Errorf("Index out of range: %d", i)
	}

	copy(slice[i:], slice[i+1:])
	return slice[:len(slice)-1], nil
}

func equal(x, y []int) bool {
	if len(x) != len(y) {
		return false
	}

	for i := range len(x) {
		if x[i] != y[i] {
			return false
		}
	}

	return true
}
