package main

import (
	"fmt"

	"github.com/Asylstyle/ap1-assignment1/task1/isbn"
)

func main() {
	numbers := []string{
		"0306406152",
		"0-306-40615-2",
		"0306406153",
		"123456789X",
		"123456789x",
		"12345X7890",
		"030640615",
	}
	for _, number := range numbers {
		status := "invalid"
		if isbn.Valid10(number) {
			status = "valid"
		}
		fmt.Printf("%-16s%s\n", number, status)
	}

	for _, prefix := range []string{"030640615", "123456789", "12345678a"} {
		digit, ok := isbn.CheckDigit(prefix)
		if ok {
			fmt.Printf("check digit for %s is %c\n", prefix, digit)
		} else {
			fmt.Printf("check digit for %s: invalid input\n", prefix)
		}
	}
}
