package main

import (
	"log"

	"github.com/kshart/strtocalc/parser"
)

// 1+1
// 1+-1
// 1+2*2
// 1/2+3-1*2
// -(1+2)*2
// (1+(1+(1)))
func main() {
	expressions := []string{
		"1+1",
		"2*2",
		"4/2",
		"1-1",
		"1.2-1.3",
		"1.2*1.3",
		"2^2",
		"1+2-3/2+2*4",
		"(12+(123+(1234)))",
		"(12+(123+(1234*3)/2)*1)^2",
	}

	for _, expression := range expressions {
		result, _ := parser.Run(expression)

		log.Println(expression, " = ", result)
	}
}
