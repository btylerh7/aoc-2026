package four

import (
	"fmt"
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
	availableLetters := map[string]int{}
	for _, letter := range inputArray {
		if letter != "?" {

			availableLetters[letter] += 1
			// availableLetters = append(availableLetters, letter)
		}
	}
	if len(availableLetters) == 1 {
		res := ""
		for k := range availableLetters {
			res = k
		}
		return res
	}
	if len(availableLetters) == 0 {
		return "r"
	}
	fmt.Printf("%v", availableLetters)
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
