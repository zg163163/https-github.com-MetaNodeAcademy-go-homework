package main

import (
	"errors"
	"fmt"
)

type Calculator struct {
	history []string
}

func (c *Calculator) add(a, b int) int {
	result := a + b
	c.addToHistory(fmt.Sprintf("add %d+%d = %d", a, b, result))
	return result
}
func (c *Calculator) subtract(a, b int) int {
	result := a - b
	c.addToHistory(fmt.Sprintf("subtract %d-%d = %d", a, b, result))
	return result
}
func (c *Calculator) multiply(a, b int) int {
	result := a * b
	c.addToHistory(fmt.Sprintf("multiply %d*%d = %d", a, b, result))
	return result
}
func (c *Calculator) divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("除数不能为0")
	}
	result := a / b
	c.addToHistory(fmt.Sprintf("divide %d/%d = %d", a, b, result))
	return result, nil
}
func (c *Calculator) sum(numbers ...int) (int, error) {
	if len(numbers) == 0 {
		return 0, errors.New("至少需要输入一个数字")
	}

	var total int
	for _, num := range numbers {
		total += num
	}
	return total, nil
}
func (c *Calculator) average(numbers ...int) (float64, error) {
	sum, err := c.sum(numbers...)
	if err != nil {
		return 0, err
	}

	average := float64(sum) / float64(len(numbers))
	return average, nil
}
func (c *Calculator) addToHistory(entry string) {
	c.history = append(c.history, entry)
}
func (c *Calculator) getHistory() []string {
	for i, value := range c.history {
		fmt.Printf("历史记录 %d: %s\n", i+1, value)
	}
	return c.history
}
func (c *Calculator) clearHistory() {
	clear(c.history)
	c.history = nil
}
func main() {
	var c = Calculator{}
	result := c.add(3, 5)
	println(result)
}
