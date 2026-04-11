package main

import "testing"

func TestRotate(t *testing.T) {
	testcases := []struct{
		in []int
		at int
		out []int
	}{
		{in: []int{1, 2, 3, 4}, at: 0, out: []int{2, 3, 4, 1}},
		{in: []int{1, 2, 3, 4}, at: 2, out: []int{4, 3, 1, 2}},
		{in: []int{1, 2, 3, 4}, at: 3, out: []int{4, 1, 2, 3}},
	}

	for _, tc := range testcases {
		actual := rotate(tc.in, tc.at)
		if !equal(actual, tc.out) {
			t.Errorf("Rotation of %v at %d is %v, not %v.\n", tc.in, tc.at, tc.out, actual)
		}
	}
}