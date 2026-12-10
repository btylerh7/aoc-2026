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
					if checkRotatedSquare(row, col, rowIndex, columnIndex, args) {
						squareCount += 1
					}
				}
			}
		}
	}
	return squareCount, nil

}

type Point struct {
	x int
	y int
}

func checkRotatedSquare(startRow int, startCol int, rowIndex int, columnIndex int, args []string) bool {
	dx := startCol - columnIndex
	dy := startRow - rowIndex
	height := len(args)
	width := len(args[0])

	bottomRight := Point{
		x: startCol - dy,
		y: startRow + dx,
	}
	bottomLeft := Point{
		x: bottomRight.x - dx,
		y: bottomRight.y - dy,
	}

	if bottomRight.x < 0 || bottomRight.y < 0 || bottomLeft.x < 0 || bottomLeft.y < 0 {
		return false
	}
	if bottomRight.x >= width || bottomRight.y >= height || bottomLeft.x >= width || bottomLeft.y >= height {
		return false
	}
	if args[bottomRight.y][bottomRight.x] != '#' {
		return false
	}
	if args[bottomLeft.y][bottomLeft.x] != '#' {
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
