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

	total_squares := 0
	for line_ind, line_str := range input {
		// fmt.Println(total_squares)
		for tree_plot_ind, tree_plot_rune := range line_str {
			// fmt.Println(line_ind, tree_plot_ind, line_str)
			// No squares where tree are absent, and no more possible squares
			if tree_plot_rune != '#' || tree_plot_ind == len(line_str) - 1 {
				continue
			}
			for remaining_inline_ind := tree_plot_ind+1; remaining_inline_ind < len(line_str); remaining_inline_ind++ {
				cur_dist := remaining_inline_ind - tree_plot_ind
				// Making sure the field is long enough
				if cur_dist + line_ind >= len(input) || cur_dist + tree_plot_ind >= len(input[0]) {
					break
				}
				if input[line_ind+cur_dist][tree_plot_ind] == '#' && input[line_ind+cur_dist][tree_plot_ind+cur_dist] == '#' && line_str[remaining_inline_ind] == '#' {
					// fmt.Println(line_ind, tree_plot_ind, cur_dist)
					total_squares++
				}
			}
		}
	}
	fmt.Println(total_squares)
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
