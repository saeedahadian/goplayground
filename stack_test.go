package main

import "testing"

func TestRemove(t *testing.T) {
	testcases := []struct{
		in []int
		i int
		out []int
	}{
		{in: []int{1, 2, 3, 4}, i: 2, out: []int{1, 2, 4}},
		{in: []int{3, 4, 2}, i: 0, out: []int{4, 2}},
	}

	for _, tc := range testcases {
		stack := FromIntStack(tc.in)
		err := stack.Remove(tc.i)
		if err != nil {
			t.Error(err)
		}

		if !Equal(*stack, tc.out) {
			t.Errorf("Failed removing %dth index from %v.", tc.i, tc.in)
		}
	}
}