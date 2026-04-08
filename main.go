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

func nonempty(s ...string) []string {
	out := make([]string, 0, len(s))

	for _, str := range s {
		if len(str) != 0 {
			out = append(out, str)
		}
	}

	return out
}
