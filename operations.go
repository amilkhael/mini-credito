package main

import (
	"errors"
	"fmt"
)

func divide(dividend, divisor int) (float64, error) {

	if divisor == 0 {
		return 0, errors.New("error division by zero")
	}
	return float64(dividend) / float64(divisor), nil
}

func main() {
	rest, err := divide(7, 2)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(rest)
}
