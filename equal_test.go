package main

import "testing"

type testcase[T comparable] struct {
	x, y []T
	eq   bool
}

func TestEqualInt(t *testing.T) {
	testcases := []testcase[int]{
		{x: []int{1, 2, 3, 4},
			y:  []int{1, 2, 3, 4},
			eq: true},
		{x: []int{1, 2, 3},
			y:  []int{1, 2, 3, 4},
			eq: false},
	}

	for _, tc := range testcases {
		if actual := equal(tc.x, tc.y); actual != tc.eq {
			t.Errorf("Expected %t while getting %t: x => %v, y => %v\n", tc.eq, actual, tc.x, tc.y)
		}
	}
}

func TestEqualString(t *testing.T) {
	testcases := []testcase[string]{
		{x: []string{"as", "db", "sd"}, y: []string{"as", "db", "sd"}, eq: true},
		{x: []string{"as", "db", "sd"}, y: []string{"as", "db"}, eq: false},
	}

	for _, tc := range testcases {
		actual := equal(tc.x, tc.y)
		if actual != tc.eq {
			t.Errorf("Expected %t while getting %t: x => %v, y => %v\n", tc.eq, actual, tc.x, tc.y)
		}
	}
}
