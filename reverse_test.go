package main

import "testing"

func TestReverse(t *testing.T) {
	testcases := []struct{
		in []int
		out []int
	}{
		{in: []int{1, 2, 3, 4}, out: []int{4, 3, 2, 1}},
		{in: []int{4, 2, 3, 1}, out: []int{1, 2, 3, 4}},
	}

	for _, tc := range testcases {
		in := make([]int, len(tc.in))
		copy(in, tc.in)

		tc.in = reverse(tc.in)
		if !equal(tc.in, tc.out) {
			t.Errorf("reversing %v failed", in)
		}
	}
}