package six

import (
	"testing"
)

type TestCase struct {
	input  []string
	output int
}

func TestPartOne(t *testing.T) {
	testCases := []TestCase{
		{[]string{"7-8", "6-9,8", "1-4,6", "5-7,6,2", "9-2,4", "3-1", "8-3"}, 6},
	}
	for _, tc := range testCases {
		inp := tc.input
		result, err := PartOne(&inp)
		if err != nil {
			t.Errorf("Error happened in running test: %v", err)
		}
		if result != tc.output {
			t.Errorf("Expected %d, but got %d", tc.output, result)
		}
	}
}
