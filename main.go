package main

import (
	"fmt"

	"github.com/NissesSenap/tmp-test-repo/calc"
)

func main() {
	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}

	fmt.Println("numbers:", nums)
	fmt.Println("sum:", calc.Sum(nums))

	if max, ok := calc.Max(nums); ok {
		fmt.Println("max:", max)
	}

	if mean, ok := calc.Mean(nums); ok {
		fmt.Printf("mean: %.2f\n", mean)
	}

	if summary, ok := calc.Summarize(nums); ok {
		fmt.Printf("summary: %+v\n", summary)
	}
}
