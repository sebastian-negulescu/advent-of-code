package day_3

import (
    "bufio"
    "fmt"
    "os"
)

func Part1() {
    f, _ := os.Open("day-3/input.txt")
    s := bufio.NewScanner(f)

    var forest []string
    for s.Scan() {
        forest = append(forest, s.Text())
    }

    squares := 0
    for row := 0; row < len(forest); row++ {
        for i := 0; i < len(forest); i++ {
	    if forest[row][i] != '#' {
	        continue
	    }
	    for j := i + 1; j < len(forest); j++ {
	    	if forest[row][j] != '#' {
		    continue
		}
		diff := j - i
	        if row + diff < len(forest) {
		    // do we have corresponding points
		    if forest[row + diff][i] == '#' && forest[row + diff][j] == '#' {
		        squares++
		    }
 		}
            }
	}
    }
    fmt.Println("Day 3, Part 1:", squares)
}

func Part2() {
    f, _ := os.Open("day-3/input.txt")
    s := bufio.NewScanner(f)

    var forest []string
    for s.Scan() {
        forest = append(forest, s.Text())
    }

    squares := 0
    for row := 0; row < len(forest); row++ {
        for i := 0; i < len(forest); i++ {
            if forest[row][i] != '#' {
                continue
            }
	    // search the square
	    for j := i + 1; j < len(forest); j++ {
	        for k := row; k < len(forest); k++ {
		    if forest[k][j] != '#' {
		        continue
		    }
		    // check the mirror
		    a := k - row
		    b := j - i
		    if row + a + b >= len(forest) {
		        continue
		    }
		    if i - a < 0 {
		        continue
		    }
		    if forest[k + b][j - a] == '#' && forest[row + b][i - a] == '#' {
		        squares++
		    }
		}
	    }
        }
    }
    fmt.Println("Day 3, Part 2:", squares)
}
