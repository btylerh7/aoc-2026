package internal

import (
	"bufio"
	"os"
)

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
