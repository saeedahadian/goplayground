package main

import "testing"

func TestComma(t *testing.T) {
	testcases := []struct {
		num    string
		result string
	}{
		{num: "12345", result: "12,345"},
		{num: "12", result: "12"},
		{num: "12345234", result: "12,345,234"},
		{num: "123123", result: "123,123"},
		{num: "1", result: "1"},
		{num : "123.34", result: "123.34"},
		{num: "123432.231", result: "123,432.231"},
		{num: "-12342.231", result: "-12,342.231"},
		{num: "-123412341234", result: "-123,412,341,234"},
		{num: "-1", result: "-1"},
	}

	for _, tc := range testcases {
		if actual := Comma(tc.num); actual != tc.result {
			t.Errorf("Comma value of %q is %q, not %q.\n", tc.num, tc.result, actual)
		}
	}
}
