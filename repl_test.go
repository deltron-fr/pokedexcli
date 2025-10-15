package main

import "testing"

func TestCleanIn(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "	hello world	",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander PIKACHU pikAZu",
			expected: []string{"charmander", "pikachu", "pikazu"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("the length of input - %v is not equal to the length of the expected result - %v", c.input, c.expected)

		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("the word - %v is not the same as the expected word - %v", word, expectedWord)
			}
		}
	}
}
