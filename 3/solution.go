package three

import (
	"strings"

	"github.com/btylerh7/aoc-2026/internal"
)

func Run(part int) (string, error) {
	var result string
	var err error
	if part == 1 {
		result, err = PartOne(nil)
	} else {
		result, err = PartTwo(nil)
	}
	if err != nil {
		return "", err
	}

	return result, nil
}

func readInputFile() ([][]string, error) {
	filepath := "one/input.txt"
	var result [][]string
	lines, err := internal.ReadInputFile(filepath)
	if err != nil {
		return result, err
	}
	for _, line := range lines {
		result = append(result, strings.Split(line, ""))
	}
	return result, nil
}

func PartOne(input *[]string) (string, error) {
	return "", nil
}
func PartTwo(input *[]string) (string, error) {
	return "", nil
}
