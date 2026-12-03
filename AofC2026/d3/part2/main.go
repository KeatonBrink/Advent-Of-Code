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
			if tree_plot_rune != '#' || tree_plot_ind >= len(line_str) - 1 {
				continue
			}
			for remaining_row_ind := line_ind; remaining_row_ind < len(input); remaining_row_ind++ {
				cur_row_offset := remaining_row_ind - line_ind

				for remaining_inline_ind := tree_plot_ind+1; remaining_inline_ind < len(line_str); remaining_inline_ind++ {
					cur_col_offset := remaining_inline_ind - tree_plot_ind
					// Checking point 2 is a tree
					if input[remaining_row_ind][remaining_inline_ind] != '#' {
						continue
					}
					fmt.Println("Starter:", line_ind, tree_plot_ind)
					fmt.Println("p2 passes", remaining_row_ind, remaining_inline_ind)
					// Calculate point 3 location
					p3_row := remaining_row_ind + cur_col_offset
					p3_col :=  remaining_inline_ind - cur_row_offset
					fmt.Println(p3_row, p3_col)
					if p3_row >= len(input) || p3_col >= len(input[0]) || p3_row < 0 || p3_col < 0 || input[p3_row][p3_col] != '#' {
						continue
					}
					fmt.Println("p3 passes", p3_row, p3_col)

					// Calculate point 4 location
					p4_row := line_ind + cur_col_offset
					p4_col := tree_plot_ind - cur_row_offset
					fmt.Println(p4_row, p4_col)
					if p4_row >= len(input) || p4_col >= len(input[0]) || p4_row < 0 || p4_col < 0 || input[p4_row][p4_col] != '#' {
						continue
					}
					fmt.Println("p4 passes", p4_row, p4_col)

					total_squares++
				}
				fmt.Println()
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
