package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{"trim and split", "  hello  world  ", []string{"hello", "world"}},
		{"mixed case", "Charmander Bulbasaur PIKACHU", []string{"charmander", "bulbasaur", "pikachu"}},
		{"empty", "", []string{}},
		{"whitespace only", "   ", []string{}},
		{"tabs and newlines", "One\tTwo\nThree", []string{"one", "two", "three"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			actual := cleanInput(tc.input)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Fatalf("cleanInput(%q) = %v; want %v", tc.input, actual, tc.expected)
			}
		})
	}
}
