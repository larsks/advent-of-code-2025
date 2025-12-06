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

func FindLargestDigit(s string, start int, limit int) (byte, int) {
	var max byte
	var pos int

	if len(s) == 1 {
		return s[0], start
	}

	//	println("---", s, "[", start, "] ---")
	for i := range len(s) - start + limit {
		c := s[start+i]
		//println("  considering ", string(c))
		if c > max {
			max = c
			pos = start + i
		}
	}

	//println("  found", string(max), "at", pos)
	return max, pos
}

func bankJoltage(bank string) (int, error) {
	if bank == "" {
		return 0, nil
	}

	joltage := 0
	digits := []byte{}
	d := byte(0)
	pos := 0

	for i := range 12 {
		d, pos = FindLargestDigit(bank, pos, 0-(11-i))
		digits = append(digits, d)
		pos++
	}

	fmt.Printf("found digits: %v\n", string(digits))
	joltage, err := strconv.Atoi(string(digits))
	if err != nil {
		return 0, fmt.Errorf("invalid: %w", err)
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
