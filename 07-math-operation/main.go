package main

import (
	"fmt"
	"strings"
)

type MathError struct {
	Operation string
	InputA    int
	InputB    int
	Message   string
}

func (e MathError) Error() string {
	var inputs []string
	if e.Operation == "Division" {
		inputs = append(inputs, fmt.Sprintf("%d / %d", e.InputA, e.InputB))
	}

	return fmt.Sprintf("Math error in %s (%s): %s",
		e.Operation, strings.Join(inputs, ", "), e.Message)
}

func Sum(numbers ...int) int {
	defer fmt.Println("Sum called")

	sum := 0
	for _, n := range numbers {
		sum += n
	}
	return sum
}

func SafeDivision(a, b int) (int, error) {
	if b == 0 {
		return 0, &MathError{
			Operation: "Division",
			InputA:    a,
			InputB:    b,
			Message:   "division by zero",
		}
	}

	return a / b, nil
}

func main() {
	fmt.Println(Sum(1, 2, 3))

	value, err := SafeDivision(10, 0)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(value)
}
