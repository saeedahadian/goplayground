package main

import (
	"strings"
	"testing"
)

func TestAreAnagrams(t *testing.T) {
	testcases := []struct {
		values      []string
		areAnagrams bool
	}{
		{values: []string{"asdf", "fdsa", "safd"}, areAnagrams: true},
		{values: []string{"asdfswe", "ewsfdsa"}, areAnagrams: true},
		{values: []string{"asdf", "asdfs"}},
	}

	for _, tc := range testcases {
		if actual := AreAnagrams(tc.values...); tc.areAnagrams != actual {
			values := strings.Join(tc.values, ",")
			t.Errorf("%q are anagrams? => expected: %t, actual: %t\n", values, tc.areAnagrams, actual)
		}
	}
}
