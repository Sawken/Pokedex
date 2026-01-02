package cleanInput

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello    world   ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "one two  three",
			expected: []string{"one", "two", "three"},
		},
		{
			input:    "   leading and trailing spaces   ",
			expected: []string{"leading", "and", "trailing", "spaces"},
		},
	}

	for _, test := range tests {
		got := CleanInput(test.input)
		want := test.expected
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got: %v, want: %v", got, want)
		}
	}
}
