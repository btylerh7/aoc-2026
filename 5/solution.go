package five

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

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

type MicrowaveProgram struct {
	total    int
	commands []string
}

func runCommand(cmd string, input int) (int, error) {
	stripped := strings.Replace(cmd, "[", "", 1)
	finalCmd := strings.Replace(stripped, "]", "", 1)

	switch {
	case finalCmd[0] == '*':
		noMult := strings.Replace(finalCmd, "*", "", 1)
		count, err := strconv.Atoi(noMult)
		if err != nil {
			return input, err
		}
		return input * count, nil
	case finalCmd[0] == '/':
		count, err := strconv.Atoi(strings.Replace(finalCmd, "/", "", 1))
		if err != nil {
			return input, err
		}
		return input / count, nil
	case strings.Contains(finalCmd, "->"):
		cmds := strings.Split(finalCmd, "->")
		a := cmds[0]
		b := cmds[1]
		currentValString := strconv.Itoa(input)
		result := strings.ReplaceAll(currentValString, a, b)
		resultInt, err := strconv.Atoi(result)
		if err != nil {
			return input, err
		}
		return resultInt, nil
	case finalCmd == "oct":
		result := strconv.FormatInt(int64(input), 8)
		resultInt, err := strconv.Atoi(result)
		if err != nil {
			return input, err
		}
		return resultInt, nil
	case finalCmd == "bksp":
		if input < 10 {
			return 0, nil
		}
		strCmd := strconv.Itoa(input)
		replaced := strCmd[:len(strCmd)-1]
		result, err := strconv.Atoi(replaced)
		if err != nil {
			return input, err
		}
		return result, nil

	default:

		count, err := strconv.Atoi(finalCmd)
		if err != nil {
			return input, err

		}
		return input + count, nil

	}
}

func makeCmdList(options []string) []string {
	result := []string{}
	for i := range len(options) {
		if slices.Contains(result, options[i]) == false {

			result = append(result, options[i])
		}
		for j := range len(options) {
			twoItems := fmt.Sprintf("%s %s", options[i], options[j])
			if slices.Contains(result, twoItems) != true {
				result = append(result, twoItems)
				for k := range len(options) {
					threeItems := fmt.Sprintf("%s %s %s", options[i], options[j], options[k])
					if slices.Contains(result, threeItems) != true {
						result = append(result, threeItems)
					}
				}
			}
		}
	}
	return result
}

func PartOne(input *[]string) (int, error) {
	args, err := internal.ParseArgs(input, "3/input.txt")
	if err != nil {
		return 0, err
	}
	program := MicrowaveProgram{0, args}
	fmt.Printf("%v", program)

	return 0, nil

}
func PartTwo(input *[]string) (int, error) {
	// args, err := internal.ParseArgs(input, "3/input.txt")
	// if err != nil {
	// 	return 0, err
	// }
	return 0, nil
}
