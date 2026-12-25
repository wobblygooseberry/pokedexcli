package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "what's good  bro  ",
			expected: []string{"what's", "good", "bro"},
		},
		{
			input:    "  ",
			expected: []string{},
		},
		{
			input:    "sup \n",
			expected: []string{"sup"},
		},
		// add more cases here
		
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.expected) {
			t.Fatalf("string length of actual is %v while string length of c.expected is %v", len(actual), len(c.expected))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Fatalf("word: %v and expected word: %v don't match", word, expectedWord)
			}
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
		}

	}
}