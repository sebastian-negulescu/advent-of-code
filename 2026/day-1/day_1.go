package day_1

import (
    "bufio"
    "fmt"
    "strconv"
    "os"
)

func Part1() {
    id_freqs := make(map[int]int)
    input, _ := os.Open("day-1/input.txt")
    input_scanner := bufio.NewScanner(input)
    for input_scanner.Scan() {
    	line := input_scanner.Text()
	id, _ := strconv.Atoi(line)
	id_freqs[id] ++
    }

    first := 0
    first_id := 0
    second := 0
    second_id := 0
    third := 0
    third_id := 0
    
    for id, freq := range id_freqs {
	if freq >= first {
	    third = second
	    third_id = second_id
	    second = first
	    second_id = first_id
	    first = freq
	    first_id = id
	} else if freq >= second {
	    third = second
	    third_id = second_id
	    second = freq
	    second_id = id
	} else if freq >= third {
	    third = freq
	    third_id = id
	}
    }

    fmt.Println("Day 1, Part 1:", first_id * second_id * third_id)
}

func Part2() {
    id_freqs := make(map[int]int)
    input, _ := os.Open("day-1/input.txt")
    input_scanner := bufio.NewScanner(input)
    for input_scanner.Scan() {
        line := input_scanner.Text()
        id, _ := strconv.Atoi(line)
        id_freqs[id] ++
    }

    first := 1000
    first_id := 0
    second := 1000
    second_id := 0
    third := 1000
    third_id := 0

    for id, freq := range id_freqs {
        if freq <= first {
            third = second
            third_id = second_id
            second = first
            second_id = first_id
	    first = freq
	    first_id = id
	} else if freq <= second {
	    third = second
	    third_id = second_id
	    second = first
	    second_id = first_id
        } else if freq <= third {
	    third = second
	    third_id = second_id
        }
    }

    fmt.Println("Day 1, Part 2:", first_id * second_id * third_id)
}