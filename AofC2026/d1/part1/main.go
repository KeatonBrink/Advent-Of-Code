package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type Pair struct {
	Key   string
	Value int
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
	fmt.Println(input)
	container_id_cnt := make(map[string]int)
	for ind := 0; ind < len(input); ind++ {
		cur_container_id := input[ind]
		container_id_cnt[cur_container_id]++
	}
	sorted := make([]Pair, 0, len(container_id_cnt))
	for k, v := range container_id_cnt {
		sorted = append(sorted, Pair{Key: k, Value: v})
	}

	slices.SortFunc(sorted, func(a,b Pair) int {
		return cmp.Compare(b.Value, a.Value)
	})

	fmt.Println(sorted[:3])

	top := sorted[:3]

	result := 1
	
	for ind := 0; ind < len(top); ind++ {
		pair := top[ind]
		num, err := strconv.Atoi(pair.Key)
		if err != nil {
			log.Fatal(err)
		}
		result = result * num
	}

	fmt.Println(result)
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
