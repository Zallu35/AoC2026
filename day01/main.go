package main

import (
	"github.com/Zallu35/AoC2026/utils"
)

func main() {
	data := utils.GetInputDataAsStrings("./inputs/day01.txt")
	counts := make(map[string]int)
	for _, item := range data {
		counts[item]++
	}

}
