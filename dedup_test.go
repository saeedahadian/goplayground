package main

import (
	"orig/internal/equal"
	"testing"
)

func TestDedup(t *testing.T) {
	testcases := []struct {
		in  []string
		out []string
	}{
		{in: []string{
			"hello",
			"how are you?",
			"good",
			"how are you?",
		},
			out: []string{
				"hello",
				"how are you?",
				"good",
			}},
		{in: []string{
			"hello",
			"how are you?",
			"good",
		},
			out: []string{
				"hello",
				"how are you?",
				"good",
			}},
		{in: []string{
			"hello",
			"how are you?",
			"how are you?",
			"good",
			"how are you?",
			"good",
			"good",
			"good",
		},
			out: []string{
				"hello",
				"how are you?",
				"good",
			}},
	}

	for _, tc := range testcases {
		inCp := make([]string, len(tc.in))
		copy(inCp, tc.in)

		if actual := dedup(tc.in); !equal.Equal(tc.out, actual) {
			t.Errorf("Failed for input: %#v => expected: %#v, actual: %#v\n", inCp, tc.out, actual)
		}
	}
}
