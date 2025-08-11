package main

import "fmt"

func main() {
	result := Seven(371)
	fmt.Println(result)
}

func Seven(n int64) []int {
	steps := 0
	var total []int
	for n >= 100 {
		lastDigit := n % 10
		rest := n / 10
		n = rest - 2*lastDigit
		steps++
	}
	total = append(total, int(n))
	total = append(total, steps)
	return total
}
