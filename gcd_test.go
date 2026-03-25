package main

import (
	"testing"
)

func TestGCD(t *testing.T) {
	testcases := []struct {
		x, y, gcd int
	}{
		{x: 12, y: 18, gcd: 6},
		{x: 20, y: 15, gcd: 5},
		{x: 14, y: 12, gcd: 2},
		{x: 1, y: 3, gcd: 1},
		{x: 2, y: 12, gcd: 2},
	}

	for _, tc := range testcases {
		if actual := gcd(tc.x, tc.y); actual != tc.gcd {
			t.Errorf("Gcd of %d and %d is %d, not %d.\n", tc.x, tc.y, tc.gcd, actual)
		}
	}
}
