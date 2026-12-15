package five

import (
	"fmt"
	"math"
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

type MicrowaveCommand struct {
	cmd   string
	count int
}

func runCommand(cmd string, input int) (int, error) {
	finalCmd := stripBrackets(cmd)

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
		rounded := math.Floor(float64(input / count))
		return int(rounded), nil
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

		strInput := strconv.Itoa(input)
		result, err := strconv.Atoi(strInput + finalCmd)
		if err != nil {
			return input, err
		}

		return result, nil

	}
}

func isNum(check string) bool {
	_, err := strconv.Atoi(check)
	return err == nil
}
func stripBrackets(cmd string) string {
	stripped := strings.Replace(cmd, "[", "", 1)
	finalCmd := strings.Replace(stripped, "]", "", 1)
	return finalCmd

}

func makeCmdList(options []string) []string {
	result := []string{}
	for i := range len(options) {
		if slices.Contains(result, options[i]) == false {
			result = append(result, options[i])
		}
		for j := range len(options) {
			// TODO sort before adding?
			twoItemsSlice := []string{options[i], options[j]}
			slices.Sort(twoItemsSlice)
			twoItems := fmt.Sprintf("%s %s", options[i], options[j])
			if slices.Contains(result, twoItems) != true {
				result = append(result, twoItems)
				for k := range len(options) {
					threeItemsSlice := []string{options[i], options[j], options[k]}
					slices.Sort(threeItemsSlice)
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

func countPrograms(input []string) ([]MicrowaveCommand, error) {
	result := []MicrowaveCommand{}
	temp := []int{}
	for _, cmd := range input {
		current := 0
		for currentCmd := range strings.SplitSeq(cmd, " ") {
			count, err := runCommand(currentCmd, current)
			if err != nil {
				return []MicrowaveCommand{}, err
			}
			current = count
		}
		if !slices.Contains(temp, current) {
			temp = append(temp, current)
			result = append(result, MicrowaveCommand{cmd, current})
		}
	}

	slices.SortFunc(result, func(a, b MicrowaveCommand) int {
		return a.count - b.count
	})

	return result, nil

}

func PartOne(input *[]string) (int, error) {
	args, err := internal.ParseArgs(input, "5/input.txt")
	if err != nil {
		return 0, err
	}

	cmds := strings.Split(args[0], " ")
	cmdList := makeCmdList(cmds)
	result, err := countPrograms(cmdList)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, prog := range result {
		fmt.Printf("%d: %s\n", prog.count, prog.cmd)
		total += prog.count
	}

	return total, nil

}
func PartTwo(input *[]string) (int, error) {
	// args, err := internal.ParseArgs(input, "3/input.txt")
	// if err != nil {
	// 	return 0, err
	// }
	return 0, nil
}
