package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(nums)
	reverse(nums)
	fmt.Println(nums)
}

func reverse(nums []int) []int {
	for i, j := 0, len(nums)-1; i < j; i, j = i+1, j-1 {
		nums[i], nums[j] = nums[j], nums[i]
	}

	return nums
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
