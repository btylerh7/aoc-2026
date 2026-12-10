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
	return checkForSquares(args, false)

}
func PartTwo(input *[]string) (int, error) {
	args, err := internal.ParseArgs(input, "3/input.txt")
	if err != nil {
		return 0, err
	}
	return checkForSquares(args, true)
}

func checkForSquares(args []string, includeRotated bool) (int, error) {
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

		for columnIndex, column := range row {
			if column != '#' {
				continue
			}

			// Check Normal Square
			for col := columnIndex + 1; col < width; col++ {
				if checkSquare(col, rowIndex, columnIndex, args) {
					squareCount += 1
				}

			}

			if !includeRotated {
				continue
			}
			for row := rowIndex + 1; row < height; row++ {
				for col := columnIndex + 1; col < width; col++ {
					if args[row][col] != '#' {
						continue
					}
					checkRotatedSquare(row, col, columnIndex, rowIndex, args)
				}
			}
		}
	}
	return squareCount, nil

}

func checkRotatedSquare(startRow int, startCol int, rowIndex int, columnIndex int, args []string) bool {
	dx := startRow - rowIndex
	dy := startCol - columnIndex
	height := len(args)
	width := len(args[0])

	bottomRightRow := startRow + dx
	bottomRightCol := startCol - dy
	bottomLeftCol := bottomRightCol - dx
	bottomLeftRow := bottomRightRow - dy

	// Already have top left, top right at this point
	if bottomRightRow > height || bottomRightCol > width || args[bottomRightRow][bottomRightCol] != '#' {
		return false
	}
	if bottomLeftCol < 0 || bottomLeftRow < 0 || args[bottomLeftRow][bottomLeftCol] != '#' {
		return false
	}

	return true
}

func checkSquare(start int, rowIndex int, columnIndex int, args []string) bool {
	leftCol := columnIndex
	rightCol := start
	squareWidth := rightCol - leftCol
	topRow := rowIndex
	bottomRow := topRow + squareWidth

	if len(args) <= bottomRow {
		return false
	}

	if args[topRow][leftCol] != '#' {
		return false
	}
	if args[topRow][rightCol] != '#' {
		return false
	}
	if args[bottomRow][leftCol] != '#' {
		return false
	}
	if args[bottomRow][rightCol] != '#' {
		return false
	}
	return true

}
