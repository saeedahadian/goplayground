package equal

import "testing"

func TestEqualInt(t *testing.T) {
	testcases := []struct {
		x, y  []int
		equal bool
	}{
		{x: []int{1, 2, 3, 4}, y: []int{1, 2, 3, 4}, equal: true},
		{x: []int{1, 2, 3, 4}, y: []int{1, 2, 3}, equal: false},
		{x: []int{1, 3, 2}, y: []int{1, 2, 3}, equal: false},
	}

	for _, tc := range testcases {
		if actual := Equal(tc.x, tc.y); actual != tc.equal {
			t.Errorf("%v and %v => equal: %t, actual:%t\n", tc.x, tc.y, tc.equal, actual)
		}
	}
}

func TestEqualString(t *testing.T) {
	testcases := []struct {
		x, y  []string
		equal bool
	}{
		{x: []string{"x", "b", "c"}, y: []string{"x", "b", "c"}, equal: true},
		{x: []string{"x", "c"}, y: []string{"x", "b", "c"}, equal: false},
		{x: []string{"x", "c", "b"}, y: []string{"x", "b", "c"}, equal: false},
	}

	for _, tc := range testcases {
		if actual := Equal(tc.x, tc.y); actual != tc.equal {
			t.Errorf("%v and %v => equal: %t, actual:%t\n", tc.x, tc.y, tc.equal, actual)
		}
	}
}
