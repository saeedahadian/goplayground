package main

import "log"

func main() {
}

func rotate(nums []int, at int) []int {
	n := len(nums)

	if at > n || at < 0 {
		log.Fatalf("Index out of range %d\n", at)
	}

	end := nums[at+1:]
	initial := nums[:at-1]
	
	result := make([]int, 0, n)

	append := func (out []int, nums []int) []int {
		for _, v := range nums {
			out = append(out, v)
		}
		return out
	}

	result = append(result, end)
	result = append(result, []int{nums[at]})
	result = append(result, initial)

	return result
}

func equal[T comparable](x, y []T) bool {
	if len(x) != len(y) {
		return false
	}

	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}

	return true
}
