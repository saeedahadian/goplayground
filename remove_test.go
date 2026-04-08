package main

import (
	"testing"
)

func TestRemove(t *testing.T) {
	testcases := []struct {
		in  []int
		i   int
		out []int
	}{
		{in: []int{1, 2, 3, 4}, i: 2, out: []int{1, 2, 4}},
		{in: []int{1, 2, 5, 2, 1, 1}, i: 0, out: []int{2, 5, 2, 1, 1}},
	}

	for _, tc := range testcases {
		actual, err := remove(tc.in, tc.i)
		if err != nil {
			t.Error(err)
		}

		if !equal(actual, tc.out) {
			t.Errorf("Failed removing %dth index", tc.i)
		}
	}
}
