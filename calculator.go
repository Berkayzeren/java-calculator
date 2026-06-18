package app

import (
	"fmt"
	"strconv"
)

// Calculator represents a simple arithmetic calculator.
// It maintains a current number and an operator.
type Calculator struct {
	num  float64
	cal  int
	text string
}

// NewCalculator returns a new Calculator instance.
func NewCalculator() *Calculator {
	return &Calculator{num: 0, cal: 0, text: ""}
}

// ArithmeticOperator performs the specified arithmetic operation.
func (c *Calculator) ArithmeticOperator(num float64) float64 {
	switch c.cal {
	case 1:
		return c.num + num
	case 2:
		return c.num - num
	case 3:
		return c.num * num
	case 4:
		if num != 0 {
			return c.num / num
		}
		return 0
	default:
		return 0
	}
}

// Enable enables the calculator.
func (c *Calculator) Enable() {
	// In Go, we don't need to explicitly enable or disable UI components.
	// This method is kept for consistency with the Java code.
}

// Disable disables the calculator.
func (c *Calculator) Disable() {
	// In Go, we don't need to explicitly enable or disable UI components.
	// This method is kept for consistency with the Java code.
}

// ButtonClicked handles button click events.
func (c *Calculator) ButtonClicked(text string) {
	c.text += text
	fmt.Println(c.text)
}

// Calculate performs the calculation based on the current operator and number.
func (c *Calculator) Calculate() float64 {
	if c.text != "" {
		num, err := strconv.ParseFloat(c.text, 64)
		if err != nil {
			return 0
		}
		return c.ArithmeticOperator(num)
	}
	return 0
}

func main() {
	calc := NewCalculator()
	calc.ButtonClicked("1")
	calc.ButtonClicked("+")
	calc.ButtonClicked("2")
	result := calc.Calculate()
	fmt.Println(result)
}