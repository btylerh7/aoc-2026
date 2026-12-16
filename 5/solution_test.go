package five

import (
	"testing"
)

type TestCase struct {
	input  string
	output int
}

func TestPartOne(t *testing.T) {
	testCases := []TestCase{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 4268},
	}
	for _, tc := range testCases {
		inp := []string{tc.input}
		result, err := PartOne(&inp)
		if err != nil {
			t.Errorf("Error happened in running test: %v", err)
		}
		if result != tc.output {
			t.Errorf("Expected %d, but got %d", tc.output, result)
		}
	}
}
