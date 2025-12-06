package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSampleInput(t *testing.T) {
	sampleInput := []string{
		"987654321111111",
		"811111111111119",
		"234234234234278",
		"818181911112111",
	}

	result, err := TotalJoltage(sampleInput)
	assert.NoError(t, err)
	assert.Equal(t, 3121910778619, result)
}

func TestFindLargestDigit(t *testing.T) {
	items := []struct {
		input    string
		start    int
		limit    int
		expected byte
	}{
		{"0123456789", 0, 0, byte('9')},
		{"0123456789", 0, -1, byte('8')},
		{"0123456789", 0, -8, byte('1')},
		{"0123456789", 5, -2, byte('7')},
	}

	for _, item := range items {
		d, _ := FindLargestDigit(item.input, item.start, item.limit)
		assert.Equal(t, item.expected, d)
	}
}
