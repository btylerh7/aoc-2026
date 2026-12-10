package three

import (
	"strings"
	"testing"
)

type TestCase struct {
	input    string
	expected int
}

func TestPartOne(t *testing.T) {
	testCases := []TestCase{
		{"#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#", 2},
		{"#.#.#\n.....\n#.#.#\n.....\n#.#.#", 5},
		{"#####\n#####\n#####\n#####\n#####", 30},
	}
	for _, tc := range testCases {
		testInput := strings.Split(tc.input, "\n")
		result, err := PartOne(&testInput)
		if err != nil {
			t.Errorf("Error running test case: %v", err)
		}

		if result != tc.expected {
			t.Errorf("Expected %d squares, but got %d", tc.expected, result)
		}
		t.Logf("Distance: %d", result)

	}
}

func TestPartTwo(t *testing.T) {
	testCases := []TestCase{
		{"#...#\n.....\n.....\n.....\n#...#", 1},
		{".#...\n....#\n.....\n#....\n...#.", 1},
		{"#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#", 6},
		{"..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..", 6},
		{"#.###\n.##.#\n##.##\n.#.#.\n.##.#", 5},
		{"#######\n#######\n#######\n#######\n#######\n#######\n#######", 196},
	}
	for _, tc := range testCases {
		testInput := strings.Split(tc.input, "\n")
		result, err := PartTwo(&testInput)
		if err != nil {
			t.Errorf("Error running test case: %v", err)
		}

		if result != tc.expected {
			t.Errorf("Expected %d squares, but got %d", tc.expected, result)
		}
		t.Logf("Distance: %d", result)
	}
}
