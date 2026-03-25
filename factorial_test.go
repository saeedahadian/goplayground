package main

import "testing"

func TestFactorial(t *testing.T) {
	testcases := []struct {
		n, factorial int
	}{
		{n: 4, factorial: 24},
		{n: 5, factorial: 120},
		{n: 1, factorial: 1},
		{n: 0, factorial: 1},
		{n: 2, factorial: 2},
	}

	for _, tc := range testcases {
		if actual := factorial(tc.n); actual != tc.factorial {
			t.Errorf("Factorial of %d is %d, not %d.\n", tc.n, tc.factorial, actual)
		}
	}
}
