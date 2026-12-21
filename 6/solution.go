package six

import (
	"fmt"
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

func buildGrid(puzzle Puzzle) {
	points := puzzle.points
	keys := []int{}
	for key := range points {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b int) int {
		return len(points[a]) - len(points[b])
	})
	corners := []int{}
	edges := []int{}
	insides := []int{}
	for _, i := range keys {
		fmt.Printf("%d: %v\n", i, points[i])
		switch len(points[i]) {
		case 2:
			corners = append(corners, i)
		case 3:
			edges = append(edges, i)

		case 4:
			insides = append(insides, i)

		default:
			fmt.Printf("What?\n")

		}
	}
	puzzle.corners = corners
	puzzle.edges = edges
	puzzle.insides = insides
	puzzle.remainingCorners = corners
	edgeRows := buildEdges(puzzle)

	for _, row := range edgeRows {
		fmt.Printf("%v\n", row)
	}
	// squareLength := 2 + (len(edges) / 4)

}

func buildEdges(p Puzzle) [][]int {
	edges := [][]int{}
	for {
		fmt.Printf("Remaining corners: %v\n", p.remainingCorners)
		if len(p.remainingCorners) == 0 {
			break
		}
		for _, i := range p.points[p.remainingCorners[0]] {
			if len(p.remainingCorners) == 0 {
				break
			}
			row := []int{p.remainingCorners[0]}
			if len(p.remainingCorners) == 1 {
				p.remainingCorners = []int{}
			}
			if len(p.remainingCorners) > 1 {
				p.remainingCorners = p.remainingCorners[1:]
			}
			row = append(row, i)
			for {
				fmt.Printf("Current row: %v\n", row)
				// Ex. Last Point is 9,
				lastItem := row[len(row)-1]
				// Everything connected to the current point, ex. 6, 2, and 5
				edgePoint := p.points[lastItem]
				nextPoint := internal.Filter(edgePoint, func(i int) bool {
					// Not
					return slices.Contains(p.edges, i) && !slices.Contains(row, i)
				})
				fmt.Printf("Next point: %v\n", nextPoint)
				// If there are no more edges, it must be a corner
				if len(nextPoint) < 1 {
					// Find which of the three connected pieces is a corner
					cornerPiece := internal.Filter(edgePoint, func(i int) bool {
						return slices.Contains(p.remainingCorners, i)
					})
					if len(cornerPiece) > 0 {
						row = append(row, cornerPiece[0])
						// Delete the corner from the remaining corners
						p.remainingCorners = slices.DeleteFunc(p.remainingCorners, func(j int) bool {
							return j == cornerPiece[0]
						})
					}
					break
				}
				row = append(row, nextPoint[0])
			}
			edges = append(edges, row)

		}
	}
	return edges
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
	buildGrid(puzzle)
	// for point, neighbors := range points {
	// 	fmt.Printf("%d: %v\n", point, neighbors)
	// }
	longestIndex := 0
	longestCount := 0
	for point, neighbors := range points {
		// if len(neighbors) > 4 {
		// 	fmt.Println("Greater than 4")
		// }
		if len(neighbors) > longestCount {
			longestCount = len(neighbors)
			longestIndex = point
		}
	}

	fmt.Printf("Longest: %d: %v\n", longestIndex, points[longestIndex])
	return longestIndex, nil

}
func PartTwo(input *[]string) (int, error) {
	// args, err := internal.ParseArgs(input, "5/input.txt")
	// if err != nil {
	// 	return 0, err
	// }
	//
	return 0, nil
}
