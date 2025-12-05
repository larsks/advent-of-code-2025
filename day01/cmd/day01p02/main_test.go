package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSampleInput(t *testing.T) {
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
		l.Operate(op)
	}

	assert.Equal(t, 6, l.Zeroes())
}

func TestMultiple(t *testing.T) {
	tests := []struct {
		initial    int
		ops        []string
		zeroes     int
		pos        int
		shouldFail bool
	}{
		{50, []string{"Rfoo"}, 0, 0, true},
		{50, []string{"R-50"}, 0, 0, true},
		{0, []string{"L01"}, 0, 99, false},
	}
	l := NewLock()

OUTER:
	for _, titem := range tests {
		l.Reset()
		l.Set(titem.initial)
		for _, op := range titem.ops {
			err := l.Operate(op)
			if err != nil {
				if titem.shouldFail {
					continue OUTER
				}
				t.Errorf("operation failed: %v", err)
			}
		}

		assert.Equal(t, titem.zeroes, l.Zeroes(), fmt.Sprintf("zero count is incorrect (%+v)", titem))
		assert.Equal(t, titem.pos, l.Position(), fmt.Sprintf("final position is incorrect (%+v)", titem))
	}

}
