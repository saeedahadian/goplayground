package main

import (
	"testing"
)

func TestEqual(t *testing.T) {
	testcases := []struct {
		s1    []string
		s2    []string
		equal bool
	}{
		{s1: []string{"2", "3", "4"}, s2: []string{"2", "3", "4"}, equal: true},
		{s1: []string{"2", "3", "4"}, s2: []string{"2", "5", "4"}, equal: false},
	}

	for _, tc := range testcases {
		if actual := Equal(tc.s1, tc.s2); actual != tc.equal {
			t.Errorf("%v vs. %v: expected %t while getting %t\n", tc.s1, tc.s2, tc.equal, actual)
		}
	}
}
