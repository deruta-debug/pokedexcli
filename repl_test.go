package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	type testCase struct {
		input    string
		expected []string
	}
	testCases := []testCase{
		{
			input:    "    ",
			expected: []string{},
		},
		{
			input:    "  hello  ",
			expected: []string{"hello"},
		},
		{
			input:    "  this is SPARTA  ",
			expected: []string{"this", "is", "sparta"},
		},
		{
			input:    "  Charmander  Bulbasaur  PIKACHU   ",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, test := range testCases {
		actual := cleanInput(test.input)
		if len(actual) != len(test.expected) {
			t.Errorf("lengths don't match: %v != %v", len(actual), len(test.expected))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := test.expected[i]
			if word != expectedWord {
				t.Errorf("cleanInput(%v) == %v, expected %v", test.input, actual, test.expected)
			}
		}
	}
}
