package calculator

import (
	"fmt"
	"strings"
)

type Calculator struct{}

func New() *Calculator {
	return &Calculator{}
}

func (c *Calculator) Calculate(operation string, a, b float64) (float64, error) {
	switch strings.ToLower(operation) {
	case "add":
		return a + b, nil
	case "subtract":
		return a - b, nil
	case "multiply":
		return a * b, nil
	case "divide":
		if b == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("unknown operation: %s (use: add, subtract, multiply, divide)", operation)
	}
}
