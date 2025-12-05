package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
)

type (
	Lock struct {
		max       int
		pos       int
		zeroCount int
	}
)

func NewLock() *Lock {
	return &Lock{
		max: 100,
		pos: 50,
	}
}

func (l *Lock) Operate(op string) error {
	if len(op) < 2 {
		return fmt.Errorf("invalid operation")
	}
	dir := op[0]
	val := op[1:]

	valInt, err := strconv.Atoi(val)
	if err != nil {
		return fmt.Errorf("invalid number")
	}

	if valInt <= 0 {
		return fmt.Errorf("number of rotations must be positive")
	}

	oldPos := l.pos
	rotations := valInt / l.max
	l.zeroCount += rotations

	switch dir {
	case 'L':
		l.pos = ((l.pos-valInt)%l.max + l.max) % l.max
		if oldPos != 0 && l.pos != 0 && l.pos > oldPos {
			l.zeroCount++
		}
	case 'R':
		l.pos = (l.pos + valInt) % l.max
		if oldPos != 0 && l.pos != 0 && l.pos < oldPos {
			l.zeroCount++
		}
	default:
		return fmt.Errorf("invalid direction")
	}

	if l.pos == 0 {
		l.zeroCount++
	}

	fmt.Printf("%02d %c %04d -> %02d (%d)\n", oldPos, dir, valInt, l.pos, l.zeroCount)

	return nil
}

func (l *Lock) Position() int {
	return l.pos
}

func (l *Lock) Set(pos int) {
	l.pos = pos % l.max
	if l.pos < 0 {
		l.pos = l.max + l.pos
	}
}

func (l *Lock) Reset() {
	l.pos = 50
	l.zeroCount = 0
}

func (l *Lock) Zeroes() int {
	return l.zeroCount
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

	lock := NewLock()
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		if err := lock.Operate(scanner.Text()); err != nil {
			log.Fatalf("lock operation failed: %v", err)
		}
	}

	fmt.Printf("zero count: %d\n", lock.Zeroes())
}
