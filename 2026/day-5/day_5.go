package day_5

import (
	"fmt"
	"bufio"
	"os"
	"strings"
	"strconv"
	"errors"
	"slices"
)

func reachable(buttons []string, number int, depth int) ([]int, error) {
	reachable_numbers := []int{number}

	if depth == 0 {
		return reachable_numbers, errors.New("depth reached")
	}

	for _, button := range buttons {
		instr := button[1:len(button)-1]
		var new_number int
		if instr == "bksp" {
			new_number = number / 10
		} else if instr == "oct" {
			octal_number := strconv.FormatInt(int64(number), 8)
			new_number, _ = strconv.Atoi(octal_number)
		} else if instr[0] == '*' {
			factor, _ := strconv.Atoi(string(instr[1]))
			new_number = number * factor
		} else if instr[0] == '/' {
			factor, _ := strconv.Atoi(string(instr[1]))
			new_number = number / factor
		} else if strings.Contains(instr, "->") {
			new_number, _ = strconv.Atoi(strings.ReplaceAll(strconv.Itoa(number), string(instr[0]), string(instr[3])))
		} else {
			digit, _ := strconv.Atoi(instr)
			new_number = number * 10 + digit
		}
		new_reachable_numbers, _ := reachable(buttons, new_number, depth - 1)
		reachable_numbers = slices.Concat(reachable_numbers, new_reachable_numbers)
	}
	return reachable_numbers, nil
}

func Part1() {
	f, _ := os.Open("day-5/input.txt")
	s := bufio.NewScanner(f)
	s.Scan()
	line := s.Text()
	buttons := strings.Fields(line)

	var tally int
	unique_reachable_numbers := make(map[int]bool)
	reachable_numbers, _ := reachable(buttons, 0, 3)
	for _, num := range reachable_numbers {
		if _, ok := unique_reachable_numbers[num]; !ok {
			unique_reachable_numbers[num] = true
			tally += num
		}
	}

	fmt.Println("Day 5, Part 1:", tally)
}

func unbound_reachable(buttons []string, number int, unique_numbers *map[int]bool) {
	(*unique_numbers)[number] = true

	for _, button := range buttons {
		instr := button[1:len(button)-1]
		var new_number int
		if instr == "bksp" {
			new_number = number / 10
		} else if instr == "oct" {
			octal_number := strconv.FormatInt(int64(number), 8)
			new_number, _ = strconv.Atoi(octal_number)
		} else if instr[0] == '*' {
			factor, _ := strconv.Atoi(string(instr[1]))
			new_number = number * factor
		} else if instr[0] == '/' {
			factor, _ := strconv.Atoi(string(instr[1]))
			new_number = number / factor
		} else if strings.Contains(instr, "->") {
			new_number, _ = strconv.Atoi(strings.ReplaceAll(strconv.Itoa(number), string(instr[0]), string(instr[3])))
		} else {
			digit, _ := strconv.Atoi(instr)
			new_number = number * 10 + digit
		}
		if _, ok := (*unique_numbers)[new_number]; !ok && new_number < 10000 {
			unbound_reachable(buttons, new_number, unique_numbers)
		}
	}
}

func Part2() {
	f, _ := os.Open("day-5/input.txt")
	s := bufio.NewScanner(f)
	s.Scan()
	line := s.Text()
	buttons := strings.Fields(line)

	var tally int
	unique_reachable_numbers := make(map[int]bool)
	unbound_reachable(buttons, 0, &unique_reachable_numbers)
	for num, _ := range unique_reachable_numbers {
		tally += num
	}

	fmt.Println("Day 5, Part 2:", tally)
}
