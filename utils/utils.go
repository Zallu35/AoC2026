package utils

import (
	"bufio"
	"fmt"
	"os"
)

func GetInputDataAsStrings(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("GetInputDataAsStrings file open error: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var output []string
	for scanner.Scan() {
		line := scanner.Text()
		output = append(output, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("GetInputDataAsStrings scanner error: %v", err)
	}
	return output, nil
}
