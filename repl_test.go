package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "pokemons: Bulb Char Sqrt",
			expected: []string{"pokemons:", "bulb", "char", "sqrt"},
		},
		{
			input:    "Pikachu CHARIZZARD",
			expected: []string{"pikachu", "charizzard"},
		},
		{
			input:    "test      bigSpace",
			expected: []string{"test", "bigspace"},
		},
		{
			input:    "",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Fatalf("expected: %d, got: %d", len(c.expected), len(actual))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Fatalf("expected: %s, got: %s", expectedWord, word)
			}
		}
	}
}
