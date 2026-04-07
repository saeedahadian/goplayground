package main

import "fmt"

func main() {
	nums := make([]int, 0, 10)

	for i := range 5 {
		nums = append(nums, i)
	}

	reverse(nums)

	fmt.Println("here", nums)
}

func reverse(nums []int) {
	n := len(nums)
	for i := n-1; i >= n/2; i-- {
		temp := nums[n-i-1]
		nums[n-i-1], nums[i] = nums[i], temp
	}
	nums = nums[n:]
}
