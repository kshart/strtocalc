package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRun(t *testing.T) {
	tests := map[string]string{
		"1+1":                       "2",
		"2*2":                       "4",
		"4/2":                       "2",
		"1-1":                       "0",
		"1.2-1.3":                   "-0.10000000000000009",
		"1.2*1.3":                   "1.56",
		"2^2":                       "4",
		"1+2-3/2+2*4":               "9.5",
		"(12+(123+(1234)))":         "1369",
		"(12+(123+(1234*3)/2)*1)^2": "3944196",
	}

	for input, output := range tests {
		t.Run(input, func(tc *testing.T) {
			value, err := Run(input)

			assert.Empty(tc, err)
			assert.Equal(tc, value, output)
		})
	}

	for input, output := range tests {
		t.Run(input, func(tc *testing.T) {
			value, err := Run(input)

			assert.Empty(tc, err)
			assert.Equal(tc, value, output)
		})
	}

	testsWithError := []string{"1.2.2+1"}

	for _, input := range testsWithError {
		t.Run(input, func(tc *testing.T) {
			_, err := Run(input)

			assert.Error(tc, err)
		})
	}
}
