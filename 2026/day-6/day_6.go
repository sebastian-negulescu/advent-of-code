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
		// mega slow
		dist := distance_to_corner(&grid, node)
		if dist > max_dist {
			max_dist = dist
			middle = node
		}
	}

	fmt.Println("Day 6, Part 1:", middle)
}

func distance_to(grid *map[int][]int, cache *map[int]map[int]int, node int, target int) int {
	if d, ok := (*cache)[node]; ok {
		return d[target]
	}
	seen := map[int]bool{ node: true }
	distances := map[int]int { node: 0 }
	fringe := []int{node}
	
	for len(fringe) > 0 {
		curr := fringe[0]
		fringe = fringe[1:]
		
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

	(*cache)[node] = distances
	return distances[target]
}

type coord struct {
	X int
	Y int
}

func rotate_clockwise_90(length int, point coord) coord {
	/*
	a b c
	d e f
	h i j

	->

	h d a
	i e b
	j f c

	a b c d e
	f g h i j
	k l m n o
	p q r s t
	u v w x y

	->

	u p k f a
	v q l g b
	w r m h c
	x s n i d
	y t o j e
	*/
	// translate to 0, 0
	point.X -= length / 2
	point.Y -= length / 2
	// flip sign of ONE coord
	temp := point.Y
	point.Y = -point.X
	point.X = temp
	// translate back
	point.X += length / 2
	point.Y += length / 2
	return point
}

func mirror_diagonal_x_y(length int, point coord) coord {
	point.X -= length / 2
	point.Y -= length / 2
	temp := point.Y
	point.Y = point.X
	point.X = temp
	point.X += length / 2
	point.Y += length / 2
	return point
}

func oriented_correctly(anchor_distances []coord, anchor_coordinates []coord) bool {
	ref := coord{anchor_coordinates[0].X - anchor_distances[0].X, anchor_coordinates[0].Y - anchor_distances[0].Y}
	for idx := range anchor_distances {
		meas := coord{anchor_coordinates[idx].X - anchor_distances[idx].X, anchor_coordinates[idx].Y - anchor_distances[idx].Y}
		if meas.X != ref.X || meas.Y != ref.Y {
			return false
		}
	}
	return true
}

func orient_anchors(side_length int, anchor_distances *[]coord, anchor_coordinates *[]coord) []string {
	transformations := make([]string, 0)
	for range 4 {
		for idx, d := range *anchor_distances {
			(*anchor_distances)[idx] = rotate_clockwise_90(side_length, d)
		}
		transformations = append(transformations, "r")
		if oriented_correctly(*anchor_distances, *anchor_coordinates) {
			return transformations	
		}
	}
	for idx, d := range *anchor_distances {
		(*anchor_distances)[idx] = mirror_diagonal_x_y(side_length, d)
	}
	transformations = append(transformations, "m")
	for range 4 {
		for idx, d := range *anchor_distances {
			(*anchor_distances)[idx] = rotate_clockwise_90(side_length, d)
		}
		transformations = append(transformations, "r")
		if oriented_correctly(*anchor_distances, *anchor_coordinates) {
			return transformations
		}
	}
	return transformations
}

func Part2() {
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

	side_length := int(math.Sqrt(float64(len(grid)))) - 1
	cache := make(map[int]map[int]int)

	corners := make([]int, 0, 4)
	for node, conns := range grid {
		if len(conns) == 2 {
			corners = append(corners, node)
		}
	}
	if distance_to(&grid, &cache, corners[0], corners[1]) != side_length {
		temp := corners[1]
		corners[1] = corners[2]
		corners[2] = temp
	}
	if distance_to(&grid, &cache, corners[0], corners[1]) != side_length {
		temp := corners[1]
		corners[1] = corners[3]
		corners[3] = temp
	}

	anchors := []int{1, 2, 3}
	anchor_coordinates := []coord{{47, 30}, {29, 59}, {56, 35}}
	// anchor_coordinates := []coord{{11, 20}, {10, 22}, {12, 20}}
	anchor_distances := make([]coord, 0, len(anchors))

	for _, anchor := range anchors {
		dist_y := (distance_to(&grid, &cache, anchor, corners[0]) + distance_to(&grid, &cache, anchor, corners[1]) - side_length) / 2
		dist_x := (distance_to(&grid, &cache, anchor, corners[1]) + distance_to(&grid, &cache, anchor, corners[2]) - side_length) / 2
		anchor_distances = append(anchor_distances, coord{dist_x, dist_y})
	}

	target := 2026
	// target := 7
	target_distances := coord{
		(distance_to(&grid, &cache, target, corners[1]) + distance_to(&grid, &cache, target, corners[2]) - side_length) / 2,
		(distance_to(&grid, &cache, target, corners[0]) + distance_to(&grid, &cache, target, corners[1]) - side_length) / 2,
	}

	transformations := orient_anchors(side_length, &anchor_distances, &anchor_coordinates)
	for _, t := range transformations {
		switch t {
		case "r":
			target_distances = rotate_clockwise_90(side_length, target_distances)
		case "m":
			target_distances = mirror_diagonal_x_y(side_length, target_distances)
		}
	}

	fmt.Print("Day 6, Part 2: ", target_distances.X + (anchor_coordinates[0].X - anchor_distances[0].X), ",", target_distances.Y + (anchor_coordinates[0].Y - anchor_distances[0].Y), "\n")
}
