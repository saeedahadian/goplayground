package main

import "testing"

func TestToeplitz(t *testing.T) {
	testcases := []struct {
		matrix     [][]int
		isToeplitz bool
	}{
		{matrix: [][]int{{1, 2, 3, 4}, {2, 1, 4, 2}, {3, 4, 1, 5}}, isToeplitz: true},
		{matrix: [][]int{{1, 2, 3, 4}, {2, 1, 4, 2}, {3, 4, 8, 5}}, isToeplitz: false},
		{matrix: [][]int{{1, 2}, {2, 2}}, isToeplitz: false},
	}

	for _, tc := range testcases {
		if actual := isToeplitz(tc.matrix); tc.isToeplitz != actual {
			t.Errorf("Matrix %#v is toeplitz? => expected: %t, actual: %t\n", tc.matrix, tc.isToeplitz, actual)
		}
	}
}
