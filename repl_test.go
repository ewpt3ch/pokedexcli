package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	// array of test cases
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input: "",
			expected: []string{},
		},
		{
			input: "thIs tHAT, THE OTHer thiNg",
			expected: []string{"this", "that,", "the", "other", "thing"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// check length of actual vs expected
		// if they don't match, test failed
		// use t.Errorf to print
		if len(actual) != len(c.expected) {
			t.Errorf("case: %s expected %d words, got %d words", c.input, len(c.expected), len(actual))
			continue
		}
		// for each word in actual check if it matches
		// corresponding word in expected
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("expected %s got %s", expectedWord, word)
			}
		}
	}
}
