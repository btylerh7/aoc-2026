package five

import (
	"slices"
	"strings"
	"testing"
)

type TestCase struct {
	input  string
	output int
}
type CommandTest struct {
	input  string
	output int
}
type CommandBuildTest struct {
	input  []string
	output []string
}

func TestCommands(t *testing.T) {
	testCases := []CommandTest{
		{"[1] [*2] [/2] [11] [1->2] [bksp] [20] [oct]", 26},
	}
	for _, tc := range testCases {
		program := MicrowaveProgram{0, []MicrowaveCommand{}}
		fin, err := program.runCommand(tc.input)
		if err != nil {
			t.Errorf("Error happened: %v", err)
		}
		// for cmd := range strings.SplitSeq(tc.input, " ") {
		// 	result, err := runCommand(cmd, fin)
		// 	fin = result
		//
		// }
		if fin != tc.output {
			t.Errorf("Expected %d, got %d", tc.output, fin)
		}

	}

}
func TestMakeCommands(t *testing.T) {
	testCases := []CommandBuildTest{
		{
			[]string{
				"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]",
			}, []string{
				"[9][oct][bksp]",
				"[9][/2][/2]",
				"[9][/2]",
				"[9][oct][/2]",
				"[9][*9][bksp]",
				"[9]",
				"[9][oct]",
				"[9][oct][oct]",
				"[9][/2][*9]",
				"[9][*9][/2]",
				"[9][9][/2]",
				"[9][*9]",
				"[9][*9][1->9]",
				"[9][9]",
				"[9][oct][9]",
				"[9][*9][oct]",
				"[9][9][oct]",
				"[9][*9][*9]",
				"[9][*9][9]",
				"[9][9][*9]",
				"[9][9][9]",
			},
		},
	}
	for _, tc := range testCases {
		program := MicrowaveProgram{0, []MicrowaveCommand{}}
		err := program.buildCommandListV2(tc.input, 3)
		if err != nil {
			t.Errorf("Error making cmd list: %v", err)
		}
		program.filterUniqueNumbers()
		outputCheck := []string{}
		for _, cmd := range program.Commands {
			t.Logf("%s, %d\n", cmd.cmd, cmd.count)
			if cmd.count == 0 {
				continue
			}
			outputCheck = append(outputCheck, strings.ReplaceAll(cmd.cmd, " ", ""))
		}
		if len(outputCheck) == 0 {
			t.Errorf("Nothing found...")
		}
		if slices.Compare(outputCheck, tc.output) != 0 {
			for i := range len(outputCheck) - 1 {
				t.Logf("Expected %s, got %s", tc.output[i], outputCheck[i])
			}
			t.Errorf("Not match %s \n%s", outputCheck, tc.output)
		}

	}
}
func TestPartOne(t *testing.T) {
	testCases := []TestCase{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 4268},
	}
	for _, tc := range testCases {
		inp := []string{tc.input}
		result, err := PartOne(&inp)
		if err != nil {
			t.Errorf("Error happened in running test: %v", err)
		}
		if result != tc.output {
			t.Errorf("Expected %d, but got %d", tc.output, result)
		}
	}
}
