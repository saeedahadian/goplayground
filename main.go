package main

func main() {
}

func fib(n int) int {
	x, y := 1, 1
	for range n-2 {
		x, y = y, x+y
	}
	return y
}