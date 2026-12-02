package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {
	file_name := "input.txt"
	args := os.Args[1:]
	if len(args) >= 1 {
		file_name = args[0]
	}
	input, err := getInputAsLines(file_name)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(input)

	base_string := "roygbvroygbv"

	starter := "roygbv"

	// Calculate distances for faster lookup
	// Faster method would be to memo, but this map is small, and probably completed entirley during task if memo
	distance_map := make(map[string]int)

	for i1, v1 := range starter {
		for _, v2 := range starter {
			temp_dist := 0
			for i3, v3 := range base_string {
				if i3 <= i1 {
					continue
				}
				temp_dist++
				if v3 == v2 {
					distance_map[string(v1) + string(v2)] = temp_dist
					break
				}
			}
		}
	}
	// fmt.Println(distance_map)

	// Generate furthest distance map of rune to string
	furthest_dist_map := make(map[rune]string)
	for i1, v1 := range starter {
		dist_string := base_string[i1+1:i1+7]
		runes := []rune(dist_string)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		dist_string = string(runes)
		furthest_dist_map[v1] = dist_string
	}

	fmt.Println(furthest_dist_map)

	// Always starting on R
	// waypoints := string("r") + input[0]
	waypoints := input[0]
	prev_point := 'r'
	total_dist := 0
	for len(waypoints) > 0 {
		// if waypoint is end of waypoints
		// 		break
		// if iw == len(waypoints) - 1 {
		// 	break
		// }
		max_dist_string := furthest_dist_map[prev_point]
		// For the furthest distance with furthest_dist_map
		for _, v_f_dist := range max_dist_string {
			found := false
			// Look for furthest dist in remaining list of waypoints
			for i_f, v_waypoint := range waypoints {
				if v_waypoint == v_f_dist {
					found = true
					total_dist += distance_map[string(prev_point) + string(v_waypoint)]
					prev_point, waypoints = popRuneAt(waypoints, i_f)
					break
				}
			}
			if found {
				break
			}
		}
	}

	fmt.Println(total_dist)

}

func popRuneAt(s string, i int) (rune, string) {
	runes := []rune(s)
	if i < 0 || i >= len(runes) {
		panic("index out of range")
	}

	popped := runes[i]
	// Remove element at index i (Go 1.21+)
	remaining := slices.Delete(runes, i, i+1)

	return popped, string(remaining)
}

func getInputAsLines(file_name string) ([]string, error) {
	// Read in files
	f, err := os.Open(file_name)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	// Create scanner
	file_scanner := bufio.NewScanner(f)
	file_scanner.Split(bufio.ScanLines)

	// Get lines
	var text []string
	for file_scanner.Scan() {
		text = append(text, file_scanner.Text())
	}
	return text, nil
}
