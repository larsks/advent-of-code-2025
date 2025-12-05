package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/larsks/gobot/tools"
)

func CountInvalidIds(ranges string) (int, error) {
	invalidIdTotal := 0

	for id, err := range tools.RangeIterator(ranges) {
		if err != nil {
			log.Fatalf("bad range specification: %v", err)
		}

		idString := fmt.Sprintf("%d", id)
		idLen := len(idString)

		for i := range idLen / 2 {
			pattern := idString[:i+1]
			check := strings.Repeat(pattern, idLen/(i+1))
			if idString == check {
				invalidIdTotal += id
				break
			}
		}
	}

	return invalidIdTotal, nil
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

	ranges, err := io.ReadAll(inputFile)
	if err != nil {
		log.Fatalf("failed to read input: %v", err)
	}

	total, err := CountInvalidIds(string(ranges))
	if err != nil {
		log.Fatalf("invalid input: %v", err)
	}
	fmt.Printf("result: %d\n", total)
}
