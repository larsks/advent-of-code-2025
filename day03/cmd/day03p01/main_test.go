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
	assert.Equal(t, 357, result)
}
