package day_6

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"fmt"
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

func get_potential_coordinates(grid *map[int][]int, cache *map[int]map[int]int, anchors []int, anchor_coordinates []coord, target int) []coord {
	first_anchor := true
	potential := make(map[coord]int)
	for idx, anchor := range anchors {
		distance := distance_to(grid, cache, target, anchor)
		// walk the perimeter of the possible diamond that the target can be in
		for i := range distance {
			up := coord{i + anchor_coordinates[idx].X, distance - i + anchor_coordinates[idx].Y}
			down := coord{-i + anchor_coordinates[idx].X, -distance + i + anchor_coordinates[idx].Y}
			left := coord{distance - i + anchor_coordinates[idx].X, -i + anchor_coordinates[idx].Y}
			right := coord{-distance + i + anchor_coordinates[idx].X, i + anchor_coordinates[idx].Y}
			if first_anchor {
				potential[up] = 1
				potential[down] = 1
				potential[left] = 1
				potential[right] = 1
			} else {
				if _, ok := potential[up]; !ok {
					delete(potential, up)
				} else {
					potential[up]++
				}
				if _, ok := potential[down]; !ok {
					delete(potential, down)
				} else {
					potential[down]++
				}
				if _, ok := potential[left]; !ok {
					delete(potential, left)
				} else {
					potential[left]++
				}
				if _, ok := potential[right]; !ok {
					delete(potential, right)
				} else {
					potential[right]++
				}
			}
		}
		for key, val := range potential {
			if val < idx + 1 {
				delete(potential, key)
			}
		}
		first_anchor = false
	}

	potential_coordinates := make([]coord, 0, len(potential))
	for key := range potential {
		potential_coordinates = append(potential_coordinates, key)
	}
	return potential_coordinates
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

	target := 2026

	anchors := []int{1, 2, 3}
	anchor_coordinates := []coord{{47, 30}, {29, 59}, {56, 35}}
	for _, corner := range corners {
		potential_coordinates := get_potential_coordinates(&grid, &cache, anchors, anchor_coordinates, corner)
		fmt.Println(corner, len(potential_coordinates))
		if len(potential_coordinates) == 1 && corner != target {
			anchors = append(anchors, corner)
			anchor_coordinates = append(anchor_coordinates, potential_coordinates[0])
		}
	}
	fmt.Println(anchors)

	potential_coordinates := get_potential_coordinates(&grid, &cache, anchors, anchor_coordinates, target)

	fmt.Println("Day 6, Part 2:", potential_coordinates)
}
