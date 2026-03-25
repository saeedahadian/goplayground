package main

func main() {
}

func gcd(x,y int) int {
	min, max := x, y
	if y < x {
		min, max = y, x
	}

	gcd := min
	for max % gcd != 0 || min % gcd != 0 {
		gcd--
	}

	return gcd
}