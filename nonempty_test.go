package main

import (
	"iter"
	"slices"
	"testing"
)

func DoTest(t *testing.T, testcases iter.Seq[Testcase]) {
	for tc := range testcases {
		if actual := nonempty(tc.in...); !equal(actual, tc.out) {
			t.Errorf("in: %v, expected: %v, actual: %v\n", tc.in, tc.out, actual)
		}
	}
}

type Testcase struct {
	in  []string
	out []string
}

func TestNonempty(t *testing.T) {
	testcases := []Testcase{
		{in: []string{"hello", "", "how"}, out: []string{"hello", "how"}},
		{in: []string{"why", "then", "it"}, out: []string{"why", "then", "it"}},
	}

	DoTest(t, slices.Values(testcases))
}
