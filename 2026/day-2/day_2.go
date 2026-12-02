package day_2

import (
    "fmt"
    "bufio"
    "os"
    "errors"
)

func colour_to_num(colour byte) int {
    colours := map[byte]int{
        'r': 0,
        'o': 1,
        'y': 2,
        'g': 3,
        'b': 4,
        'v': 5,
    }
    return colours[colour]
}

func Part1() {
    f, _ := os.Open("day-2/input.txt")
    s := bufio.NewScanner(f)
    s.Scan()
    prog := s.Text()

    tally := 0
    prev := 0
    for idx := 0; idx < len(prog); idx++ {
	inst := colour_to_num(prog[idx])
	if inst <= prev {
	   // wrap
	   inst += 6
	}
	tally += inst - prev
	prev = colour_to_num(prog[idx])
    }
    fmt.Println("Day 2, Part 1:", tally)
}

func find_closest_lower(freqs map[int]int, pos int) (int, error) {
    cardinality := 6
    for idx := 0; idx < cardinality; idx++ {
    	if freq, ok := freqs[pos]; ok && freq != 0 {
	    freqs[pos]--
	    return pos, nil
	}
        if pos == 0 {
            pos = 6
        }
	pos--
    }
    return -1, errors.New("nothing found")
}

func Part2() {
    f, _ := os.Open("day-2/input.txt")
    s := bufio.NewScanner(f)
    s.Scan()
    prog := s.Text()

    freqs := make(map[int]int)
    for idx := 0; idx < len(prog); idx++ {
        inst := colour_to_num(prog[idx])
	freqs[inst]++
    }

    tally := 0
    pos := 0
    for idx := 0; idx < len(prog); idx++ {
        closest, err := find_closest_lower(freqs, pos)
	if err != nil {
            fmt.Println("error!")
	    return
        }

	new_pos := closest
	if closest <= pos {
	    closest += 6
        }
	tally += closest - pos
	pos = new_pos
    }
    fmt.Println("Day 2, Part 2:", tally)
}



