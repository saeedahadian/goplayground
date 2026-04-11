package equal

func equal[T comparable](x, y []T) bool {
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
