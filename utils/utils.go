package utils

import (
	"bufio"
	"fmt"
	"os"
)

func GetInputDataAsStrings(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		fmt.Printf("Error reading data: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var output []string
	for scanner.Scan() {
		line := scanner.Text()
		output = append(output, line)
	}
	return output
}
