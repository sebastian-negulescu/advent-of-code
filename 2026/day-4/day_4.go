package day_4

import (
	"bufio"
	"fmt"
	"os"
	"errors"
)

func comp(a string, b string) (string, string, error) {
	new_a := []byte(a)
	new_b := []byte(b)
	if len(a) < len(b) { return "", "", errors.New("no match") }
	for i := 0; i < len(b); i++ {
		if a[i] != b[i] {
			if a[i] == '?' {
				new_a[i] = new_b[i]
			} else if b[i] == '?' {
				new_b[i] = new_a[i]
			} else {
				return "", "", errors.New("no match")
			}
		}
	}
	return string(new_a), string(new_b), nil
}

func min_sequence(barcode string) int {
	for i := 1; i < len(barcode); i++ {
		// check if substring repeats across the string
		temp_barcode := barcode
		sequence := barcode[:i]
		var replacement string
		var err error
		same := true
		for j := 1; j < (len(barcode) + i - 1) / i; j++ {
			lower := i * j
			upper := min(lower + i, len(temp_barcode))
			sequence, replacement, err = comp(sequence, temp_barcode[lower:upper])
			temp_barcode = temp_barcode[:lower] + replacement + temp_barcode[upper:]
			if err != nil {
				same = false
				break
			}
		}
		if same {
			return i
		}
	}
	return len(barcode)
}

func Part1() {
	f, _ := os.Open("day-4/input.txt")
	s := bufio.NewScanner(f)

	tally := 0
	for s.Scan() {
		barcode := s.Text()
		tally += min_sequence(barcode)
	}

	fmt.Println("Day 4, Part 1:", tally)
}

func Part2() {
	f, _ := os.Open("day-4/input.txt")
	s := bufio.NewScanner(f)

	var barcode string
	for s.Scan() {
		barcode = barcode + s.Text()
	}

	tally := min_sequence(barcode)
	fmt.Println("Day 4, Part 2:", tally)
}
