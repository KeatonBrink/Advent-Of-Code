package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Machine struct {
	indicator_lights []bool
	buttons          [][]int
	joltage          []int
}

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
	// fmt.Println(input)
	var machines []Machine
	max_joltage := -1
	for _, line := range input {
		fields := strings.Fields(line)

		indicator_light_str := fields[0]
		indicator_light_str = indicator_light_str[1 : len(indicator_light_str)-1]
		var indicator_lights []bool
		for _, char := range indicator_light_str {
			if char == '.' {
				indicator_lights = append(indicator_lights, false)
			} else {
				indicator_lights = append(indicator_lights, true)
			}
		}

		joltage_str := fields[len(fields)-1]
		joltage_str = joltage_str[1 : len(joltage_str)-1]
		joltage_slc := strings.Split(joltage_str, ",")
		joltage := make([]int, 0)
		for _, val := range joltage_slc {
			val_int, err := strconv.Atoi(val)
			if err != nil {
				fmt.Println(err)
				return
			}
			if val_int > max_joltage {
				max_joltage = val_int
			}
			joltage = append(joltage, val_int)
		}

		cur_machine := Machine{indicator_lights, make([][]int, 0), joltage}

		fields = fields[1 : len(fields)-1]

		for _, button := range fields {
			cur_holder := make([]int, len(joltage))
			button = button[1 : len(button)-1]
			button_slc := strings.Split(button, ",")
			for _, button_char := range button_slc {
				cur_joltage_affect, err := strconv.Atoi(button_char)
				if err != nil {
					fmt.Println(err)
					return
				}
				cur_holder[cur_joltage_affect] = 1
			}
			cur_machine.buttons = append(cur_machine.buttons, cur_holder)
			// fmt.Println(cur_holder)
		}
		// fmt.Println(cur_machine.indicator_lights, cur_machine.buttons, cur_machine.joltage)
		machines = append(machines, cur_machine)
	}

	total_pushes := 0

	for debug_ind, machine := range machines {
		// fmt.Println(debug_ind, allIndicatorLightSolutions(machine.buttons, machine.joltage))

		memo := make(map[string]int)

		val, _ := recursiveBifurcation(memo, machine.joltage, machine.buttons)
		fmt.Println(debug_ind, val)
		total_pushes += val
	}

	fmt.Println(total_pushes)
}

func allIndicatorLightSolutions(buttons [][]int, joltage []int) [][]int {
	var solved_button_configs [][]int
	var indicator_light []bool
	for _, jotlage_val := range joltage {
		indicator_light = append(indicator_light, jotlage_val&1 == 1)
	}
	// Getting all combination of toggled buttons
	max := 1 << len(buttons)
	for cur_toggled_button_bit_mask := 1; cur_toggled_button_bit_mask < max; cur_toggled_button_bit_mask++ {
		current_indicator_light_buttons := make([]bool, len(buttons))
		for i := range current_indicator_light_buttons {
			current_indicator_light_buttons[i] = (cur_toggled_button_bit_mask & (1 << i)) != 0
		}
		// fmt.Println(current_indicator_light_buttons)
		cur_indicator_lights := make([]bool, len(indicator_light))
		for potential_toggled_button_ind, is_button_toggled := range current_indicator_light_buttons {
			if is_button_toggled {
				toggled_button := buttons[potential_toggled_button_ind]
				// fmt.Println(toggled_button)
				for toggled_button_indicator_ind, toggled_button_indicator := range toggled_button {
					if toggled_button_indicator == 1 {
						cur_indicator_lights[toggled_button_indicator_ind] = !cur_indicator_lights[toggled_button_indicator_ind]
					}
				}
			}
		}
		// fmt.Println(cur_indicator_lights)
		is_same := true
		for ind2, val2 := range cur_indicator_lights {
			if val2 != indicator_light[ind2] {
				is_same = false
				break
			}
		}
		if is_same {
			var var_temp_buttons []int
			for ind2, val := range current_indicator_light_buttons {
				if val {
					var_temp_buttons = append(var_temp_buttons, ind2)
				}
			}
			solved_button_configs = append(solved_button_configs, var_temp_buttons)
		}
		// fmt.Println()
	}

	// fmt.Println()
	return solved_button_configs
}

func stringifyJoltages(input []int) string {
	sorted_input := make([]int, len(input))

	copy(sorted_input, input)

	slices.Sort(sorted_input)

	// A new slice to hold the string representations
	var stringsSlice []string

	// Iterate over the integer slice and convert each element
	for _, i := range sorted_input {
		stringsSlice = append(stringsSlice, strconv.Itoa(i))
	}

	// Join the string slice into a single string with a delimiter (e.g., a comma and space)
	result := strings.Join(stringsSlice, ",")

	return result
}

// Algorithm Description came from advent of code reddit, this is my attempt
// at writing it down in go
// https://www.reddit.com/r/adventofcode/comments/1pk87hl/2025_day_10_part_2_bifurcate_your_way_to_victory/
func recursiveBifurcation(memo map[string]int, joltages []int, buttons [][]int) (int, map[string]int) {
	// fmt.Println(memo)
	fmt.Println(joltages)
	// fmt.Println(buttons)

	empty_joltages := true
	for _, joltage := range joltages {
		if joltage > 0 {
			empty_joltages = false
			break
		}
	}
	string_state := stringifyJoltages(joltages)
	if empty_joltages {
		memo[string_state] = 0
		return 0, memo
	}
	memo_val, ok := memo[string_state]
	if ok {
		return memo_val, memo
	}
	is_even_joltage := true
	for _, temp_jolt := range joltages {
		if temp_jolt&1 != 0 {
			is_even_joltage = false
			break
		}
	}
	var button_options [][]int
	if !is_even_joltage {
		button_options = allIndicatorLightSolutions(buttons, joltages)
	} else {
		button_options = make([][]int, 1)
		button_options[0] = make([]int, 0)
	}
	min := -1
	// var min_button_option []int
	fmt.Println(button_options)
	for _, button_option := range button_options {
		var temp_button_amount int
		next_joltages := make([]int, len(joltages))
		copy(next_joltages, joltages)
		// fmt.Println("Modifying next joltages")
		// fmt.Println(next_joltages)
		// fmt.Println(buttons)
		for _, button_pressed_ind := range button_option {
			button_pressed := buttons[button_pressed_ind]
			for joltage_modification, is_pressed := range button_pressed {
				if is_pressed == 1 {
					// fmt.Println(joltage_modification)
					next_joltages[joltage_modification]--
				}
			}
		}
		// fmt.Println(next_joltages)
		negative_joltage := false
		for next_joltage_ind, next_joltage := range next_joltages {
			if next_joltage < 0 {
				negative_joltage = true
				break
			}
			next_joltages[next_joltage_ind] /= 2
		}
		if negative_joltage {
			continue
		}
		temp_button_amount, memo = recursiveBifurcation(memo, next_joltages, buttons)
		temp_button_amount *= 2
		temp_button_amount += len(button_option)

		fmt.Println(temp_button_amount)

		if min < 0 || min > temp_button_amount {
			min = temp_button_amount
			// min_button_option = button_option
		}
	}
	// fmt.Println(min, min_button_option)

	if min < 0 {
		min = 10000000

	}
	memo[string_state] = min
	return min, memo

}

func Transpose[T any](m [][]T) [][]T {
	if len(m) == 0 {
		return nil
	}

	rows := len(m)
	cols := len(m[0])

	// Allocate transposed matrix
	t := make([][]T, cols)
	for i := range t {
		t[i] = make([]T, rows)
	}

	// Transpose
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			t[j][i] = m[i][j]
		}
	}

	return t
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
