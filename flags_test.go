package main

import "testing"

func TestEcho(t *testing.T) {
	testcases := []struct{
		input string
		expected string
	}{
		{input: "a bc def", expected: "a bc def\n"},
		{input: "-s / a bc def", expected: "a/bc/def\n"},
		{input: "-n a bc def", expected: "a bc def"},
	}

	for _, tc := range testcases {

	}
}