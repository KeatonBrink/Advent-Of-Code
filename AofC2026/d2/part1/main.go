package main

import (
	"bufio"
	"fmt"
	"os"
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
	fmt.Println(distance_map)



	// Always starting on R
	// waypoints := string("r") + input[0]
	waypoints := input[0]
	prev_point := 'r'
	total_dist := 0
	for _, waypoint := range waypoints {
		total_dist += distance_map[string(prev_point) + string(waypoint)]
		prev_point = waypoint
	}

	fmt.Println(total_dist)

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
