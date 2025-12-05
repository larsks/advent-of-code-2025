package main

import (
	"testing"
)

func Test1(t *testing.T) {
	sequence := []string{
		"L68",
		"L30",
		"R48",
		"L5",
		"R60",
		"L55",
		"L1",
		"L99",
		"R14",
		"L82",
	}

	l := NewLock()

	for _, op := range sequence {
		if err := l.Operate(op); err != nil {
			t.FailNow()
		}
	}

	if z := l.Zeroes(); z != 3 {
		t.Errorf("got %d, expected 3", z)
	}
}
