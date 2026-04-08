package main

func main() {
}

func equal(x, y []string) bool {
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

func nonempty(strings ...string) []string {
	i := 0
	for _, s := range strings {
		if len(s) != 0 {
			strings[i] = s
			i++
		}
	}
	return strings[:i]
}
