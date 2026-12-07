package one

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

// https://janert.me/blog/2025/go-reading-a-plain-text-file/
// https://yourbasic.org/golang/sort-map-keys-values/

type ContainerId struct {
	Key   int
	Count int
}

func Run(part int) (string, error) {
	if part == 1 {
		return PartOne()
	}
	return PartTwo()
}

func readInputFile() (map[int]int, error) {
	filename := "one/input.txt"
	containerIdCount := make(map[int]int)
	file, err := os.Open(filename)
	if err != nil {
		return containerIdCount, err
	}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		currentId := scanner.Text()
		val, err := strconv.Atoi(currentId)
		if err != nil {
			fmt.Printf("Error converting %s to number: %v", currentId, err)
		}
		if count, ok := containerIdCount[val]; ok {
			containerIdCount[val] = count + 1
			continue
		}
		containerIdCount[val] = 1
	}
	err = scanner.Err()
	if err != nil {
		return containerIdCount, err
	}
	return containerIdCount, nil
}

func PartOne() (string, error) {

	containerIdCount, err := readInputFile()
	if err != nil {
		return "", err
	}
	containerIdSort := make([]ContainerId, 0, len(containerIdCount))
	for k, v := range containerIdCount {
		containerIdSort = append(containerIdSort, ContainerId{k, v})
	}
	slices.SortFunc(containerIdSort, func(a, b ContainerId) int {
		return cmp.Compare(b.Count, a.Count)
	})
	result := containerIdSort[0].Key * containerIdSort[1].Key * containerIdSort[2].Key
	return strconv.Itoa(result), nil
}

func PartTwo() (string, error) {
	containerIdCount, err := readInputFile()
	if err != nil {
		return "", err
	}
	containerIdSort := make([]ContainerId, 0, len(containerIdCount))
	for k, v := range containerIdCount {
		containerIdSort = append(containerIdSort, ContainerId{k, v})
	}
	slices.SortFunc(containerIdSort, func(a, b ContainerId) int {
		return cmp.Compare(a.Count, b.Count)
	})
	result := containerIdSort[0].Key * containerIdSort[1].Key * containerIdSort[2].Key
	return strconv.Itoa(result), nil
}
