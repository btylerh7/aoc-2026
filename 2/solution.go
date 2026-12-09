package two

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/btylerh7/aoc-2026/internal"
)

func processInputFile() ([]string, error) {
	result, err := internal.ReadInputFile("two/input.txt")
	var args []string
	if err != nil {
		return args, err
	}
	args = strings.Split(result[0], "")
	return args, nil

}

type Position struct {
	currentVal string
	position   string
}

func goToWaypoint(input string, current Position) Position {
	points := "roygbv"
	reachedEnd := false
	if current.position != "v" {
		currentRun := strings.Split(points, current.position)[1]
		currentLetters := strings.SplitSeq(currentRun, "")
		for letter := range currentLetters {
			current.currentVal += letter
			if letter == input {
				reachedEnd = true
				break
			}
		}
	}
	if !reachedEnd {
		currentLetters := strings.SplitSeq(points, "")
		for letter := range currentLetters {
			current.currentVal += letter
			if letter == input {
				reachedEnd = true
				break
			}

		}
	}
	current.position = input
	return current
}
func distanceFrom(start string, end string) int {
	waypoints := "roygbv"
	dist := 0
	reachedEnd := false
	if start != "v" {
		remaining := strings.Split(waypoints, start)[1]
		for letter := range strings.SplitSeq(remaining, "") {
			dist += 1
			if letter == end {
				reachedEnd = true
				break
			}
		}
	}
	if !reachedEnd {
		for letter := range strings.SplitSeq(waypoints, "") {
			dist += 1
			if letter == end {
				reachedEnd = true
				break
			}
		}
	}
	return dist
}
func getDistanceFromString(args []string, current Position) (int, error) {
	for _, waypoint := range args {
		current = goToWaypoint(waypoint, current)
	}
	dist := len(current.currentVal) - 1
	return dist, nil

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
	current := Position{"r", "r"}
	args, err := internal.ParseArgs(input, "2/input.txt")
	if err != nil {
		return 0, fmt.Errorf("Unable to parse arguments: %v", err)
	}
	inputString := strings.Split(args[0], "")
	fmt.Printf("Input string: %v\n", inputString)

	return getDistanceFromString(inputString, current)

}
func PartTwo(input *[]string) (int, error) {
	current := Position{"r", "r"}
	args, err := internal.ParseArgs(input, "2/input.txt")
	if err != nil {
		return 0, fmt.Errorf("Unable to parse arguments: %v", err)
	}
	inputString := strings.Split(args[0], "")
	slices.SortFunc(inputString, func(a string, b string) int {
		distA := distanceFrom(current.position, a)
		distB := distanceFrom(current.position, b)
		return distB - distA
	})
	return getDistanceFromString(inputString, current)
}
