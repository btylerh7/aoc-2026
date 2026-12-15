package five

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/btylerh7/aoc-2026/internal"
)

type MicrowaveProgram struct {
	Total    int
	Commands []MicrowaveCommand
}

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
func (mp *MicrowaveProgram) runCommand(input string) (int, error) {
	maxCount := 10000
	total := 0
	for command := range strings.SplitSeq(input, " ") {
		cmd := mp.stripBrackets(command)

		switch {
		case cmd[0] == '*':
			noMult := strings.Replace(cmd, "*", "", 1)
			count, err := strconv.Atoi(noMult)
			if err != nil {
				return 0, err
			}
			newTotal := total * count
			if newTotal < maxCount {
				total = newTotal
			}
		case cmd[0] == '/':
			count, err := strconv.Atoi(strings.Replace(cmd, "/", "", 1))
			if err != nil {
				return 0, err
			}
			rounded := math.Floor(float64(total / count))
			newTotal := int(rounded)
			if newTotal < maxCount {
				total = newTotal
			}
			total = int(rounded)
		case strings.Contains(cmd, "->"):
			cmds := strings.Split(cmd, "->")
			a := cmds[0]
			b := cmds[1]
			currentValString := strconv.Itoa(total)
			result := strings.ReplaceAll(currentValString, a, b)
			resultInt, err := strconv.Atoi(result)
			if err != nil {
				return 0, err
			}
			if resultInt < maxCount {
				total = resultInt
			}
		case cmd == "oct":
			result := strconv.FormatInt(int64(total), 8)
			resultInt, err := strconv.Atoi(result)
			if err != nil {
				return 0, err
			}
			if resultInt < maxCount {
				total = resultInt
			}
		case cmd == "bksp":
			if total < 10 {
				return 0, nil
			}
			strCmd := strconv.Itoa(total)
			replaced := strCmd[:len(strCmd)-1]
			result, err := strconv.Atoi(replaced)
			if err != nil {
				return 0, err
			}
			if result < maxCount {
				total = result
			}

		default:
			strInput := strconv.Itoa(total)
			result, err := strconv.Atoi(strInput + cmd)
			if err != nil {
				return 0, err
			}

			if result < maxCount {
				total = result
			}

		}

	}
	return total, nil
}

func spamButton(buttons []string) int {

}

// [9] [*9] [/2] [1->9] [oct] [bksp]
func (mp *MicrowaveProgram) buildCommandListV2(options []string, maxButtons int) error {
	result := []string{}
	counts := []int{}
	for i := range len(options) {
		res := []string{}
		currentTot := 0
		for {
			res = append(res, options[i])
			fmt.Println(strings.Join(res, " "))
			tot, err := mp.runCommand(strings.Join(res, " "))
			if err != nil {
				return err
			}
			fmt.Println(tot)
			if tot == currentTot {
				break
			}
			if slices.Contains(counts, tot) {
				break
			}
			result = append(result, strings.Join(res, " "))
			counts = append(counts, tot)

		}
		res = []string{}
		res = append(res, options[i])
		for j := range len(options) {
			res = append(res, options[j])
			fmt.Println(strings.Join(res, " "))
			tot, err := mp.runCommand(strings.Join(res, " "))
			if err != nil {
				return err
			}
			fmt.Println(tot)
			if tot == currentTot {
				break
			}
			if slices.Contains(counts, tot) {
				break
			}
			result = append(result, strings.Join(res, " "))
			counts = append(counts, tot)

		}
	}
	final := []MicrowaveCommand{}
	for i := range len(result) {
		final = append(final, MicrowaveCommand{result[i], counts[i]})
	}
	mp.Commands = final
	return nil
}

// Takes a list of possible options (ex. [9] [*9] [/2]) and returns all the possible combinations of commands
func (mp *MicrowaveProgram) buildCommandList(options []string) error {
	result := []string{}
	counts := []int{}
	for i := range len(options) {
		if slices.Contains(result, options[i]) == false {
			result = append(result, options[i])
			cmdRes, err := mp.runCommand(result[len(result)-1])
			if err != nil {
				return err
			}
			counts = append(counts, cmdRes)
		}
		for j := range len(options) {
			twoItemsSlice := []string{options[i], options[j]}
			slices.Sort(twoItemsSlice)
			twoItems := fmt.Sprintf("%s %s", options[i], options[j])
			if slices.Contains(result, twoItems) != true {
				result = append(result, twoItems)
				cmdRes, err := mp.runCommand(result[len(result)-1])
				if err != nil {
					return err
				}
				counts = append(counts, cmdRes)

				for k := range len(options) {
					threeItemsSlice := []string{options[i], options[j], options[k]}
					slices.Sort(threeItemsSlice)
					threeItems := fmt.Sprintf("%s %s %s", options[i], options[j], options[k])
					if slices.Contains(result, threeItems) != true {
						result = append(result, threeItems)
						cmdRes, err := mp.runCommand(result[len(result)-1])
						if err != nil {
							return err
						}
						counts = append(counts, cmdRes)
					}
				}
			}
		}
	}
	final := []MicrowaveCommand{}
	for i := range len(result) {
		final = append(final, MicrowaveCommand{result[i], counts[i]})
	}
	mp.Commands = final
	return nil

}
func (mp *MicrowaveProgram) filterUniqueNumbers() {
	input := mp.Commands
	result := []MicrowaveCommand{}
	temp := []int{}
	for _, cmd := range input {
		if !slices.Contains(temp, cmd.count) {
			result = append(result, cmd)
			temp = append(temp, cmd.count)
		}
	}
	slices.SortFunc(result, func(a, b MicrowaveCommand) int {
		return a.count - b.count
	})
	mp.Commands = result
}

func (mp *MicrowaveProgram) getCommandTotal() {
	for _, cmd := range mp.Commands {
		fmt.Printf("%d: %s\n", cmd.count, cmd.cmd)
		mp.Total += cmd.count
	}
}

type MicrowaveCommand struct {
	cmd   string
	count int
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
	program := MicrowaveProgram{0, []MicrowaveCommand{}}
	err = program.buildCommandList(cmds)
	if err != nil {
		return 0, err
	}
	program.filterUniqueNumbers()
	program.getCommandTotal()

	return program.Total, nil

}
func PartTwo(input *[]string) (int, error) {
	// args, err := internal.ParseArgs(input, "3/input.txt")
	// if err != nil {
	// 	return 0, err
	// }
	return 0, nil
}
