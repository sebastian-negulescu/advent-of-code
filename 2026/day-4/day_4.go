package day_4

import (
    "bufio"
    "fmt"
    "os"
    "errors"
)

func comp(a string, b string) (string, error) {
     ret := []byte(a)
     if len(a) < len(b) { return "", errors.New("no match") }
     for i := 0; i < len(b); i++ {
         if a[i] != b[i] {
	     if a[i] == '?' {
	         ret[i] = b[i]
	     } else if b[i] != '?' {
	         return "", errors.New("no match")
             }
	 }
     }
     return string(ret), nil
}

func min_sequence(barcode string) int {
    for i := 1; i < len(barcode); i++ {
        // check if substring repeats across the string
	sequence := barcode[:i]
	var err error
	same := true
	for j := 1; j < len(barcode) / i; j++ {
	    lower := i * j
	    upper := min(lower + i, len(barcode))
	    sequence, err = comp(sequence, barcode[lower:upper])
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

func Part2() {}