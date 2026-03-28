package main

import "testing"

func TestHighestPowerOf2(t *testing.T) {
	testcases := []struct{
		value int
		p int
	}{
		{value: 0, p: -1},
		{value: 3, p: 1},
		{value: 4, p: 2},
		{value: 6, p: 2},
		{value: 8, p: 3},
	}

	for _, tc := range testcases {
		if actual, _ := highestPowerOf2(tc.value); actual != tc.p {
			t.Errorf("Highest power of %d is %d, not %d.", tc.value, tc.p, actual)
		}
	}
}

func TestPopCount(t *testing.T) {
	testcases := []struct {
		value    uint64
		popCount int
	}{
		{value: 1, popCount: 1},
		{value: 2, popCount: 1},
		{value: 6, popCount: 2},
		{value: 4, popCount: 1},
	}

	for _, tc := range testcases {
		if actual := PopCount(tc.value); tc.popCount != actual {
			t.Errorf("PopCount of %d is %d, not %d.\n", tc.value, tc.popCount, actual)
		}
	}
}
