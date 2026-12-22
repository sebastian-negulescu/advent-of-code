package day_6

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"fmt"
	"math"
)

func distance_to_corner(grid *map[int][]int, node int) int {
	seen := map[int]bool{ node: true }
	distances := map[int]int { node: 0 }
	fringe := []int{node}
	
	for len(fringe) > 0 {
		curr := fringe[0]
		fringe = fringe[1:]
		
		if len((*grid)[curr]) == 2 {
			return distances[curr]
		}

		// add neighbours
		for _, conn := range (*grid)[curr] {
			if _, ok := seen[conn]; !ok {
				fringe = append(fringe, conn)
				seen[conn] = true
			}
			if _, ok := distances[conn]; !ok {
				distances[conn] = distances[curr] + 1
			}
		}
	}

	return -1 
}

func Part1() {
	f, _ := os.Open("day-6/input.txt")
	s := bufio.NewScanner(f)

	grid := make(map[int][]int)
	for s.Scan() {
		line := s.Text()
		tokens := strings.Split(line, "-")

		node, _ := strconv.Atoi(tokens[0])
		if _, ok := grid[node]; !ok {
			grid[node] = make([]int, 0)
		}
		for c := range strings.SplitSeq(tokens[1], ",") {
			conn, _ := strconv.Atoi(c)
			grid[node] = append(grid[node], conn)
			if _, ok := grid[conn]; !ok {
				grid[conn] = make([]int, 0, 1)
			}
			grid[conn] = append(grid[conn], node)
		}
	}

	var middle int
	var max_dist int
	for node, _ := range grid {
		dist := distance_to_corner(&grid, node)
		if dist > max_dist {
			max_dist = dist
			middle = node
		}
	}

	fmt.Println("Day 6, Part 1:", middle)
}

func distance_to(grid *map[int][]int, node int, target int) int {
	seen := map[int]bool{ node: true }
	distances := map[int]int { node: 0 }
	fringe := []int{node}
	
	for len(fringe) > 0 {
		curr := fringe[0]
		fringe = fringe[1:]
		
		if target == curr {
			return distances[curr]
		}

		// add neighbours
		for _, conn := range (*grid)[curr] {
			if _, ok := seen[conn]; !ok {
				fringe = append(fringe, conn)
				seen[conn] = true
			}
			if _, ok := distances[conn]; !ok {
				distances[conn] = distances[curr] + 1
			}
		}
	}

	return -1 
}

type coord struct {
	X int
	Y int
}

func Part2() {
	f, _ := os.Open("day-6/sample_input_1.txt")
	s := bufio.NewScanner(f)

	grid := make(map[int][]int)
	for s.Scan() {
		line := s.Text()
		tokens := strings.Split(line, "-")

		node, _ := strconv.Atoi(tokens[0])
		if _, ok := grid[node]; !ok {
			grid[node] = make([]int, 0)
		}
		for c := range strings.SplitSeq(tokens[1], ",") {
			conn, _ := strconv.Atoi(c)
			grid[node] = append(grid[node], conn)
			if _, ok := grid[conn]; !ok {
				grid[conn] = make([]int, 0, 1)
			}
			grid[conn] = append(grid[conn], node)
		}
	}

	side_length := int(math.Sqrt(float64(len(grid)))) - 1

	corners := make([]int, 0, 4)
	for node, conns := range grid {
		if len(conns) == 2 {
			corners = append(corners, node)
		}
	}

	target := 7 
	anchors := [3]int{1, 2, 3}
	coordinates := [3]coord{{11, 20}, {10, 22}, {12, 20}}
	for idx, anchor := range anchors {
		distance := distance_to(&grid, target, anchor)
		// walk the perimeter of the possible diamond that the target can be in
		for i := 0; i < distance; i++ {
			// up
			p := coord{i, distance - i}
			// down
			p = coord{-i, -distance + i}
			// left
			p = coord{distance - i, -i}
			// right
			p = coord{-distance + i, i}
		}
	}

	fmt.Println("Day 6, Part 2:")
}
