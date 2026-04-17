package equal

func Equal[T comparable](x, y []T) bool {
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

func EqualStringToIntMap(m1, m2 map[string]int) bool {
	if len(m1) != len(m2) {
		return false
	}

	n := len(m1)

	keys := make([]string, 0, n)
	for k := range m1 {
		keys = append(keys, k)
	}

	for _, k := range keys {
		if m1[k] != m2[k] {
			return false
		}
	}

	return true
}
