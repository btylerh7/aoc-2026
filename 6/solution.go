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
func getGrid(p Puzzle) ([][]int, error) {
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
		return grid, fmt.Errorf("Uhhh... No corner piece found...")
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
	// centerCoord := ((squareSize - 1) / 2)
	return grid, nil
}

func getCenterCoord(grid [][]int) int {
	centerCoord := (len(grid) - 1) / 2
	return grid[centerCoord][centerCoord]
}

// [ 1  3  7  2  4]    [0 0 0 0 0]
// [21 10 13 20 19]    [0 0 0 0 0]
// [22 33 35 55 60]    [0 0 0 0 0]
// [42 83 85 75 80]    [0 0 0 0 0]
// [52 63 89 95 90]    [0 0 0 0 0]
func rotateGrid(grid [][]int) [][]int {
	length := len(grid)
	newGrid := make([][]int, length)
	for i := range length {
		newGrid[i] = make([]int, length)
	}
	for col := range length {
		for row := range length {
			newGrid[col][length-row-1] = grid[row][col]
		}
	}
	return newGrid
}

type Coord struct {
	x   int
	y   int
	val int
}

func checkPoints(grid [][]int, points []Coord) bool {
	coordPlane := make([][]int, 200)

	one := []int{0, 0}
	for row := range len(grid) {
		for col := range len(grid) {
			if grid[row][col] == 1 {
				one = []int{row, col}
				fmt.Printf("Row one is at %d, %d \n", row, col)
				break
			}

		}
	}
	center := ((len(grid) - 1) / 2)
	one = []int{one[0] - center, one[1] - center}
	for i := range 200 {
		coordPlane[i] = make([]int, 100)
	}
	// for _, coord := range points {
	// 	if grid[coord.x][coord.y] != coord.val {
	// 		return false
	// 	}
	// }
	fmt.Printf("One is at %d, %d\n", one[0], one[1])
	return true
}
func Run(part int) (string, error) {
	if part == 1 {
		result, err := PartOne(nil)
		if err != nil {
			return "", err
		}
		return strconv.Itoa(result), nil
	} else {
		x, y, err := PartTwo(nil)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("%d, %d", x, y)
		return result, nil

	}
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
	grid, err := getGrid(puzzle)
	if err != nil {
		return 0, err
	}
	result := getCenterCoord(grid)
	return result, nil

}
func PartTwo(input *[]string) (int, int, error) {
	args, err := internal.ParseArgs(input, "6/input.txt")
	if err != nil {
		return 0, 0, err
	}
	points, err := getPoints(args)
	if err != nil {
		return 0, 0, err
	}
	puzzle := Puzzle{points, []int{}, []int{}, []int{}, []int{}}
	result, err := getGrid(puzzle)
	if err != nil {
		return 0, 0, err
	}
	coords := []Coord{
		{47, 30, 1},
		{29, 59, 2},
		{56, 35, 3},
	}
	for i := range 4 {
		fmt.Printf("Rotating grid %d time", i)
		if checkPoints(result, coords) == false {
			if i == 4 {
				return 0, 0, fmt.Errorf("Not enough rotating...")
			}
			result = rotateGrid(result)
			continue
		}
		for row := range len(result) {
			for col := range len(result) {
				if result[row][col] == 2026 {
					return row, col, nil
				}
			}
		}
	}
	return 0, 0, fmt.Errorf("Unable to find after rotating...")
}
