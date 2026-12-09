package three

import (
	"fmt"
	"strconv"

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

func PartOne(input *[]string) (int, error) {
	args, err := internal.ParseArgs(input, "3/input.txt")
	if err != nil {
		return 0, err
	}

	width := len(args[0])
	height := len(args)

	for _, arg := range args {
		fmt.Println(arg)
	}

	squareCount := 0
	for rowIndex, row := range args {
		if rowIndex == (height - 1) {
			break
		}

		// rowSplit := strings.Split(row, "")
		for columnIndex, column := range row {
			if column != '#' {
				continue
			}
			for i := columnIndex + 1; i < width; i++ {
				s := SquareCheck{i, row, rowIndex, columnIndex, args, height}
				if checkSquare(s) {
					squareCount += 1
				}

			}
		}
	}
	return squareCount, nil
}

type SquareCheck struct {
	start       int
	row         string
	rowIndex    int
	columnIndex int
	args        []string
	height      int
}

func checkRotatedSquare(s SquareCheck) bool {

	return true
}

func checkSquare(s SquareCheck) bool {
	// Not a tree
	if s.row[s.start] != '#' {
		return false
	}

	// Check for trees on the bottom of the square
	bottomRowIndex := s.rowIndex + (s.start - s.columnIndex)

	// If there's not enough rows left to make a square
	if bottomRowIndex >= s.height {
		return false
	}
	bottomRowOfSquare := s.args[bottomRowIndex]

	// bottom left
	if bottomRowOfSquare[s.start] != '#' {
		return false
	}

	// bottom right
	if bottomRowOfSquare[s.columnIndex] != '#' {
		return false
	}
	return true

}
func PartTwo(input *[]string) (int, error) {
	return 0, nil
}
