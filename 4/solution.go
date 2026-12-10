package four

import (
	"strconv"
	"strings"

	"github.com/btylerh7/aoc-2026/internal"
)

func Run(part int) (string, error) {
	var result int
	var err error
	if part == 1 {
		result, err = PartOne(nil)
	} else {
		result, err = PartTwo(nil)
	}
	if err != nil {
		return "", err
	}

	return strconv.Itoa(result), nil
}

func printBarcode(input string, length int) string {
	inputLength := len(input)
	result := []byte{}
	for i := range length {
		result = append(result, input[i%inputLength])
	}
	return string(result)
}

func getMinInstructionCount(input string) int {
	return 0

}

// o??v???y

func findIdealSequence(input string) string {
	inputArray := strings.Split(input, "")
	availableLetters := []string{}
	for _, letter := range inputArray {
		if letter != "?" {
			availableLetters = append(availableLetters, letter)
		}
	}
	if len(availableLetters) == 1 {
		return availableLetters[0]
	}
	if len(availableLetters) == 0 {
		return "r"
	}
	return ""

}

func PartOne(input *[]string) (int, error) {
	_, err := internal.ParseArgs(input, "3/input.txt")
	if err != nil {
		return 0, err
	}
	return 0, nil

}
func PartTwo(input *[]string) (int, error) {
	_, err := internal.ParseArgs(input, "3/input.txt")
	if err != nil {
		return 0, err
	}
	return 0, nil
}
