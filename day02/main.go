package main

import (
	"io/ioutil"
	"regexp"
	"fmt"
	"strconv"
)

func allEqualsDiv(str string, divs int) bool {
	strlen := len(str)
	substrlen := strlen / divs
	substr := str[:substrlen]
	for j := 1; j < divs; j ++ {
		if substr != str[substrlen*j:substrlen*(j+1)] {
			return false
		}
	}
	return true
}

func allEquals(str string) bool {
	strlen := len(str)
	for i := 2; i <= strlen; i++ {
		if strlen % i != 0 {
			continue
		}
		if allEqualsDiv(str, i) {
			return true
		}
	}
	return false
}

func Solve(filename string) [2]int {
	file, _ := ioutil.ReadFile(filename)
	regex := *regexp.MustCompile(`(\d+)-(\d+)`)
	res := regex.FindAllStringSubmatch(string(file), -1)
	part1 := 0
	part2 := 0
	var low int
	var high int
	var lowStr string
    for _, value := range res {
		low, _ = strconv.Atoi(value[1])
		high, _ = strconv.Atoi(value[2])
		for i := low; i <= high; i++ {
			lowStr = strconv.Itoa(i)
			if allEqualsDiv(lowStr, 2) {
				part1 += i
			}
			if allEquals(lowStr) {
				part2 += i
			}
		}
    }
	return [2]int{part1, part2}
}

func main() {
	fmt.Println(Solve("input.txt"))
}
