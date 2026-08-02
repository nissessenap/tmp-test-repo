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

	summary := calc.Summarize(nums)
	fmt.Printf("summary: count=%d sum=%d min=%d max=%d mean=%.2f median=%.2f\n",
		summary.Count, summary.Sum, summary.Min, summary.Max, summary.Mean, summary.Median)
}
