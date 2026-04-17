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

	for x, xv := range m1 {
		if yv, ok := m2[x]; !ok || xv != yv {
			return false
		}
	}

	return true
}
