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

	total_instructions := 0
	// For each barcode
	for _, barcode := range input {
		// Starting at an instruction block size of 1 and growing up
		for cur_length := 1; cur_length <= len(barcode); cur_length++ {
			// Get the base instruction block based on slice from barcode
			base_instruction_block := []rune(barcode[:cur_length])
			// copy the barcode to a temporary slice for proving/modifying
			temp_barcode := barcode
			instruction_block_match := true
			// While there is more barcode to compare
			for len(temp_barcode) > 0 {
				// if is not necessary, but illustrative
				// If there is less of the temp_barcode left, then only compare the necessary chunch available
				if len(base_instruction_block) > len(temp_barcode) {
					base_instruction_block = base_instruction_block[:len(temp_barcode)]
				}
				for base_instruction_block_ind, base_instruction_block_rune := range base_instruction_block {
					// fmt.Println(string(base_instruction_block_rune), string(temp_barcode[base_instruction_block_ind]))
					if base_instruction_block_rune != rune(temp_barcode[base_instruction_block_ind]) && base_instruction_block_rune != '?' && rune(temp_barcode[base_instruction_block_ind]) != '?' {
						instruction_block_match = false
						break
					}
					if base_instruction_block_rune == '?' {
						// fmt.Println(cur_length, string(base_instruction_block))
						base_instruction_block[base_instruction_block_ind] = rune(temp_barcode[base_instruction_block_ind])
						// fmt.Println(string(base_instruction_block))
					}
					// fmt.Println()
				}
				if !instruction_block_match {
					// fmt.Println("Hello")
					break
				}
				if len(temp_barcode) > cur_length {
					// fmt.Println(temp_barcode)
					temp_barcode = temp_barcode[cur_length:]
					// fmt.Println(temp_barcode)
					// fmt.Println()


				} else {
					temp_barcode = ""
				}

			}
			if instruction_block_match {
				fmt.Println(barcode, string(barcode[:cur_length]), cur_length)
				total_instructions += cur_length
				break
			}
		}
	}
	fmt.Println(total_instructions)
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
