package main

import "testing"

func TestFib(t *testing.T) {
	testcases := []struct{
		n, fib int
	}{
		{n: 4, fib: 3},
		{n: 3, fib: 2},
		{n: 1, fib: 1},
		{n: 5, fib: 5},
	}

	for _, tc := range testcases {
		if actual := fib(tc.n); actual != tc.fib {
			t.Errorf("Fib of %d is %d, not %d.\n", tc.n, tc.fib, actual)
		}
	}
}