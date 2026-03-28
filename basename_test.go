package main

import "testing"

func TestBasename(t *testing.T) {
	testcases := []struct {
		name     string
		basename string
	}{
		{name: "a/b/c.go", basename: "c"},
		{name: "c.d.go", basename: "c.d"},
		{name: "abc", basename: "abc"},
	}

	for _, tc := range testcases {
		if actual := Basename(tc.name); tc.basename != actual {
			t.Errorf("Basename of %q is %q, not %q", tc.name, tc.basename, actual)
		}
	}
}
