package two

import (
	"fmt"
	"strings"

	"github.com/btylerh7/aoc-2026/internal"
)

func Run(part int) (string, error) {
	if part == 1 {
		return PartOne()
	}
	return PartTwo()
}
func readInputFile() ([]string, error) {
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
	return current
}
func PartOne() (string, error) {
	args, err := readInputFile()
	if err != nil {
		return "", err
	}
	current := Position{"r", "r"}
	for _, waypoint := range args {

		current = goToWaypoint(waypoint, current)
	}
	return "", nil

}
func PartTwo() (string, error) {
	return "", nil
}
