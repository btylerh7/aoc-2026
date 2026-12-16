package five

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/btylerh7/aoc-2026/internal"
)

type MicrowaveProgram struct{}

func (mp *MicrowaveProgram) isNum(check string) bool {
	_, err := strconv.Atoi(check)
	return err == nil
}
func (mp *MicrowaveProgram) stripBrackets(cmd string) string {
	stripped := strings.Replace(cmd, "[", "", 1)
	finalCmd := strings.Replace(stripped, "]", "", 1)
	return finalCmd

}

// Runs a specified command (ex. "[9] [*9]") and returns the final result
func (mp *MicrowaveProgram) runCommand(input string, current int) (int, error) {
	cmd := mp.stripBrackets(input)

	switch {
	case cmd[0] == '*':
		noMult := strings.Replace(cmd, "*", "", 1)
		count, err := strconv.Atoi(noMult)
		if err != nil {
			return 0, err
		}
		return current * count, nil
	case cmd[0] == '/':
		count, err := strconv.Atoi(strings.Replace(cmd, "/", "", 1))
		if err != nil {
			return 0, err
		}
		rounded := math.Floor(float64(current / count))
		return int(rounded), nil
	case strings.Contains(cmd, "->"):
		cmds := strings.Split(cmd, "->")
		a := cmds[0]
		b := cmds[1]
		currentValString := strconv.Itoa(current)
		result := strings.ReplaceAll(currentValString, a, b)
		resultInt, err := strconv.Atoi(result)
		if err != nil {
			return 0, err
		}
		return resultInt, nil
	case cmd == "oct":
		result := strconv.FormatInt(int64(current), 8)
		resultInt, err := strconv.Atoi(result)
		if err != nil {
			return 0, err
		}
		return resultInt, nil
	case cmd == "bksp":
		if current < 10 {
			return 0, nil
		}
		strCmd := strconv.Itoa(current)
		replaced := strCmd[:len(strCmd)-1]
		result, err := strconv.Atoi(replaced)
		if err != nil {
			return 0, err
		}
		return result, nil

	default:
		strInput := strconv.Itoa(current)
		result, err := strconv.Atoi(strInput + cmd)
		if err != nil {
			return 0, err
		}
		return result, nil
	}

}

type state struct {
	value int
	step  int
}

// Originally, I did way overcomplicate this. But then I saw some other solutions and figured out a better way
// Other solution that inspired me: https://www.youtube.com/watch?v=6Sd30nRr56I
// How breath first search works: https://www.youtube.com/watch?v=xlVX7dXLS64
func (mp MicrowaveProgram) breadthFirstSearch(buttons []string, part int) (int, error) {
	queue := []state{{0, 0}}

	seen1 := []int{}
	seen2 := []int{}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, button := range buttons {
			nextVal, err := mp.runCommand(button, current.value)
			if err != nil {
				return 0, err
			}
			if slices.Contains(seen2, nextVal) || nextVal > 9999 {
				continue
			}
			if current.step+1 <= 3 {
				seen1 = append(seen1, nextVal)
			}
			seen2 = append(seen2, nextVal)
			queue = append(queue, state{nextVal, current.step + 1})
		}

	}
	total1 := 0
	total2 := 0
	for _, val := range seen1 {
		total1 += val
	}
	for _, val := range seen2 {
		total2 += val
	}

	if part == 1 {
		return total1, nil
	}
	return total2, nil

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
	args, err := internal.ParseArgs(input, "5/input.txt")
	if err != nil {
		return 0, err
	}

	cmds := strings.Split(args[0], " ")
	program := MicrowaveProgram{}
	total, err := program.breadthFirstSearch(cmds, 1)
	if err != nil {
		return 0, err
	}
	return total, nil

}
func PartTwo(input *[]string) (int, error) {
	args, err := internal.ParseArgs(input, "5/input.txt")
	if err != nil {
		return 0, err
	}

	cmds := strings.Split(args[0], " ")
	program := MicrowaveProgram{}
	total, err := program.breadthFirstSearch(cmds, 2)
	if err != nil {
		return 0, err
	}
	return total, nil
}
