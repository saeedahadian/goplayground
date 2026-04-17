package equal

import "testing"

func TestEqualStringToIntMap(t *testing.T) {
	testcases := []struct {
		m1    map[string]int
		m2    map[string]int
		equal bool
	}{
		{m1: map[string]int{
			"saeed": 29,
			"ali":   30,
		}, m2: map[string]int{
			"saeed": 29,
			"ali":   30,
		}, equal: true},
		{m1: map[string]int{
			"saeed": 29,
			"ali":   30,
		}, m2: map[string]int{
			"ali":   30,
			"saeed": 29,
		}, equal: true},
		{m1: map[string]int{
			"saeed": 0,
			"ali":   30,
		}, m2: map[string]int{
			"ali":   30,
			"hamed": 19,
		}, equal: false},
		{m1: map[string]int{
			"saeed": 29,
			"ali":   30,
		}, m2: map[string]int{
			"saeed": 40,
			"ali":   30,
		}, equal: false},
	}

	for _, tc := range testcases {
		if actual := EqualStringToIntMap(tc.m1, tc.m2); actual != tc.equal {
			t.Errorf("%v vs. %v? actual: %t, expected: %t\n", tc.m1, tc.m2, actual, tc.equal)
		}
	}
}
