package main

func main() {
}

func factorial(n int) int {
	result := 1
	for i := range n {
		result *= i + 1
	}
	return result
}
