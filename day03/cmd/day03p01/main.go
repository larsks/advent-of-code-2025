package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

func bankJoltage(bank string) (int, error) {
	if bank == "" {
		return 0, nil
	}
	maxVal := [2]byte{0, 0}
	maxPos := 0

	for i := range len(bank) - 1 {
		c := bank[i]
		if c > maxVal[0] {
			maxVal[0] = c
			maxPos = i
		}
	}

	for i := range len(bank) - maxPos - 1 {
		c := bank[maxPos+i+1]
		if c > maxVal[1] {
			maxVal[1] = c
		}
	}

	joltage, err := strconv.Atoi(fmt.Sprintf("%c%c", maxVal[0], maxVal[1]))
	if err != nil {
		return 0, fmt.Errorf("invalid input: %w", err)
	}

	return joltage, nil
}

func TotalJoltage(banks []string) (int, error) {
	total := 0
	for _, bank := range banks {
		j, err := bankJoltage(bank)
		if err != nil {
			return 0, fmt.Errorf("invalid input: %v", err)
		}
		total += j
	}
	return total, nil
}

func main() {
	flag.Parse()

	var inputFile *os.File
	var err error
	if flag.NArg() == 1 {
		inputFile, err = os.Open(flag.Arg(0))
		if err != nil {
			log.Fatalf("failed to open input file: %v", err)
		}
		defer inputFile.Close()
	} else {
		inputFile = os.Stdin
	}

	data, err := io.ReadAll(inputFile)
	if err != nil {
		log.Fatalf("failed to read input: %v", err)
	}

	banks := strings.Split(string(data), "\n")
	total, err := TotalJoltage(banks)
	if err != nil {
		log.Fatalf("invalid input: %v", err)
	}
	fmt.Printf("result: %d\n", total)
}
