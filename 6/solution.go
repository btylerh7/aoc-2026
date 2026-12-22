package six

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/btylerh7/aoc-2026/internal"
)

type Points map[int][]int

type Puzzle struct {
	points           Points
	corners          []int
	edges            []int
	insides          []int
	remainingCorners []int
}

func getPoints(instructions []string) (Points, error) {
	result := Points{}
	for _, inst := range instructions {
		splitText := strings.Split(inst, "-")
		id, err := strconv.Atoi(splitText[0])
		if err != nil {
			return Points{}, err
		}
		neighbors := strings.SplitSeq(splitText[1], ",")
		for neighbor := range neighbors {
			num, err := strconv.Atoi(neighbor)
			if err != nil {
				return Points{}, err
			}
			if !slices.Contains(result[id], num) {
				result[id] = append(result[id], num)
			}
			if !slices.Contains(result[num], id) {
				result[num] = append(result[num], id)
			}
		}
	}
	return result, nil

}

// Puzzle already has points
func getCenterCoord(p Puzzle) (int, error) {
	points := p.points
	keys := []int{}
	for key := range points {
		keys = append(keys, key)
	}
	squareSize := int(math.Sqrt(float64(len(keys))))
	fmt.Println("Grid")
	grid := make([][]int, squareSize)
	for i := range squareSize {
		grid[i] = make([]int, squareSize)
		fmt.Printf("%v\n", grid[i])
	}
	firstCorner, err := internal.Find(keys, func(key int) bool {
		return len(points[key]) == 2
	})
	if err != nil {
		return 0, fmt.Errorf("Uhhh... No corner piece found...")
	}

	seenPoints := []int{}

	// [4 0 0]
	// [0 0 0]
	// [0 0 0]

	grid[0][0] = firstCorner
	seenPoints = append(seenPoints, firstCorner)

	// [4 9 0]
	// [1 0 0]
	// [0 0 0]
	grid[0][1] = points[firstCorner][0]
	grid[1][0] = points[firstCorner][1]

	// 4, 1, 9
	seenPoints = append(seenPoints, points[firstCorner]...)
	fmt.Printf("Square size is %d\n", squareSize)

	for row := range squareSize {
		for col := range squareSize {
			if row == 0 && col == 0 {
				continue
			}
			currentValue := grid[row][col]
			fmt.Printf("Checking %d at row %d, col %d\n", currentValue, row, col)
			currentNeighbors := points[currentValue]
			switch len(currentNeighbors) {
			case 2:
				for _, neighbor := range currentNeighbors {
					if slices.Contains(seenPoints, neighbor) {
						continue
					}
					if row == squareSize-1 && col == 0 {
						grid[row][col+1] = neighbor
					}

				}

			case 3:

				// fmt.Printf("Found edge piece: %d\n", currentValue)
				for _, neighbor := range currentNeighbors {
					if slices.Contains(seenPoints, neighbor) {
						continue
					}
					nextLen := len(points[neighbor])
					isEdge := nextLen == 2 || nextLen == 3
					switch {
					// Top edge
					case row == 0 && col != 0:
						if isEdge {
							grid[row][col+1] = neighbor
						} else {
							grid[row+1][col] = neighbor
						}
					// Right edge
					case col == squareSize-1:
						if isEdge {
							grid[row+1][col] = neighbor
						} else {
							grid[row][col-1] = neighbor
						}
					// Bottom edge
					case row == squareSize-1:
						if isEdge {
							grid[row][col+1] = neighbor
						} else {
							grid[row-1][col] = neighbor
						}
					// Left edge
					default:
						if isEdge {
							grid[row+1][col] = neighbor
						} else {
							grid[row][col+1] = neighbor
						}
					}

				}
			default:
				for _, neighbor := range currentNeighbors {
					if slices.Contains(seenPoints, neighbor) {
						continue
					}
					diagonalUp := grid[row-1][col+1]
					if slices.Contains(points[diagonalUp], neighbor) {
						grid[row][col+1] = neighbor
					} else {
						grid[row+1][col] = neighbor
					}
				}
			}
			seenPoints = append(seenPoints, currentValue)

		}
	}
	fmt.Println("Results")
	for _, row := range grid {
		fmt.Printf("%v\n", row)

	}
	centerCoord := ((squareSize - 1) / 2)
	return grid[centerCoord][centerCoord], nil
}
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
	args, err := internal.ParseArgs(input, "6/input.txt")
	if err != nil {
		return 0, err
	}
	points, err := getPoints(args)
	if err != nil {
		return 0, err
	}
	puzzle := Puzzle{points, []int{}, []int{}, []int{}, []int{}}
	result, err := getCenterCoord(puzzle)
	if err != nil {
		return 0, err
	}
	return result, nil

}
func PartTwo(input *[]string) (int, error) {
	// args, err := internal.ParseArgs(input, "5/input.txt")
	// if err != nil {
	// 	return 0, err
	// }
	//
	return 0, nil
}
