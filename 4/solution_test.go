package four

import (
	"testing"
)

type PrintCase struct {
	input    string
	length   int
	expected string
}

type SeqCase struct {
	input  string
	output string
}

func TestIdealSequence(t *testing.T) {
	testCases := []SeqCase{
		{"??b????", "b"},
		{"???????", "r"},
	}
	for _, tc := range testCases {
		result := findIdealSequence(tc.input)
		if result != tc.output {
			t.Errorf("Expected %s, but got %s", tc.output, result)
		}
	}
}
func TestPrint(t *testing.T) {
	testCases := []PrintCase{
		{"rgb", 10, "rgbrgbrgbr"},
	}
	for _, tc := range testCases {
		result := printBarcode(tc.input, tc.length)
		if result != tc.expected {
			t.Errorf("Expected %s, but got %s", tc.expected, result)
		}
	}
}
