package main

import (
	"bufio"
	"regexp"
	"fmt"
	"strconv"
	"os"
)


func Solve(filename string) [2]int {
	
	regex := *regexp.MustCompile(`(\d)`)
	part1 := 0
	part2 := 0
	var first int
	var second int
	var num int

	file, _ := os.Open(filename)
    defer file.Close()
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
        line := scanner.Text()
		res := regex.FindAllStringSubmatch(string(line), -1)
		fmt.Println(res)
		first = 0
		for i, value := range res {
			num, _ = strconv.Atoi(value[1])
			if num > first && i < len(res) - 1 {
				first = num
				second = 0
			} else if num > second {
				second = num
			}
		}
		part1 += first * 10 + second
	}
	return [2]int{part1, part2}
}

func main() {
	fmt.Println(Solve("input.txt"))
}
