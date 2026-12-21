package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/btylerh7/aoc-2026/1"
	"github.com/btylerh7/aoc-2026/2"
	"github.com/btylerh7/aoc-2026/3"
	"github.com/btylerh7/aoc-2026/5"
	"github.com/btylerh7/aoc-2026/6"
)

func main() {
	args := os.Args[1:]

	if len(args) < 2 {
		handleErr("Must specify an exercise and part")
	}

	exercise, err := strconv.Atoi(args[0])
	if err != nil {
		handleErr("Must provide an integer(1 or 2) for exercise number")
	}
	part, err := strconv.Atoi(args[1])
	if err != nil {
		handleErr("Must provide an integer(1 or 2) for part number")
	}
	if part < 1 || part > 2 {
		handleErr("Must provide a part number of 1 or 2")
	}
	result := ""
	switch exercise {
	case 1:
		result, err = one.Run(part)
	case 2:
		result, err = two.Run(part)
	case 3:
		result, err = three.Run(part)
	case 5:
		result, err = five.Run(part)
	case 6:
		result, err = six.Run(part)
	default:
		handleErr(fmt.Sprintf("Must provide a valid exercise, got %d\n", exercise))

	}
	if err != nil {
		handleErr(fmt.Sprintf("An error happened: %v", err))
	}
	fmt.Println(result)

}

func handleErr(err string) {
	fmt.Println(err)
	os.Exit(1)
}
