package main

import (
	"bufio"
	"os"
	"strconv"
	"fmt"
)

func positiveMod(a, b int) int {
	if (a >= 0) {
		return a % b
	}
	return (a%b + b) % b
}

func Solve(filename string) [2]int {
	file, _ := os.Open(filename)
    defer file.Close()
	scanner := bufio.NewScanner(file)
	password := 50
	var oldPassword int
	part1 := 0
	part2 := 0
    for scanner.Scan() {
        line := scanner.Text()
		num, _ := strconv.Atoi(line[1:])
		if (line[0] == 'L') {
			oldPassword = password
			password -= num
			if (oldPassword != 0) {
				password -= 100
			}
			part2 -= password / 100
		} else {
			password += num
			part2 += password / 100
		}
		password = positiveMod(password, 100)
		fmt.Println(line, password, part2)
		if (password == 0) {
			part1++
		}
    }
	return [2]int{part1, part2}
}

func main() {
	fmt.Println(Solve("input.txt"))
}
