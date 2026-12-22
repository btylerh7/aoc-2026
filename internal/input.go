package internal

import (
	"bufio"
	"fmt"
	"os"
)

func Find[T any](s []T, f func(t T) bool) (T, error) {
	var result T
	for _, item := range s {
		if f(item) == true {
			result = item
			return result, nil

		}
	}
	return result, fmt.Errorf("Unable to find item")

}

func Filter[T any](s []T, f func(t T) bool) []T {
	result := []T{}
	for _, item := range s {
		if f(item) == true {
			result = append(result, item)
		}
	}
	return result

}

func ParseArgs(input *[]string, inputPath string) ([]string, error) {
	var args []string
	if input != nil {
		args = *input
	} else {
		fileOutput, err := ReadInputFile(inputPath)
		if err != nil {
			return args, err
		}
		args = fileOutput
	}
	return args, nil

}
func ReadInputFile(filepath string) ([]string, error) {
	var result []string
	file, err := os.Open(filepath)
	if err != nil {
		return result, err
	}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		result = append(result, scanner.Text())
	}
	err = scanner.Err()
	if err != nil {
		return result, err
	}
	return result, nil

}
