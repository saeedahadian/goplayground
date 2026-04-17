package main

import (
	"orig/internal/equal"
	"testing"
)

func TestDedupadj(t *testing.T) {
	testcases := []struct{
		in []string
		out []string
	}{
		{in: []string{"a", "b", "c", "d"}, out: []string{"a", "b", "c", "d"}},
		{in: []string{"a", "a", "b", "c"}, out: []string{"a", "b", "c"}},
		// {in: []string{"a", "b", "b", "c"}, out: []string{"a", "b", "c"}},
		// {in: []string{"a", "b", "b", "c", "d", "d", "e"}, out: []string{"a", "b", "c", "d", "e"}},
		// {in: []string{"a", "b", "b", "b", "c"}, out: []string{"a", "b", "c"}},
	}

	for _, tc := range testcases {
		inCp := make([]string, len(tc.in))
		copy(inCp, tc.in)

		if actual := dedupadj(tc.in); !equal.Equal(actual, tc.out) {
			t.Errorf("Failed to deduplicate adjacent strings in %v. Actual output is %v.", inCp, actual)
		}
	}
}