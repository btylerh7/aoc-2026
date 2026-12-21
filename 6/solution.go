package six

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/btylerh7/aoc-2026/internal"
)

type Point map[int]int

func getPoints(instructions []string) Point {
	result := Point{}
	// for _, inst := range instructions {
	// 	splitText := strings.Split(inst, "-")
	// 	id := splitText[0]
	// 	neighbors := strings.Split(splitText[1], ",")
	// 	for _, neighbor := range neighbors {
	// 		result[id]
	// 	}
	// }
	return result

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
	fmt.Printf("Args: \n%v", args)

	return 0, nil

}
func PartTwo(input *[]string) (int, error) {
	// args, err := internal.ParseArgs(input, "5/input.txt")
	// if err != nil {
	// 	return 0, err
	// }
	//
	return 0, nil
}
