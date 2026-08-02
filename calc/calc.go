// Package calc provides small, pure arithmetic helpers.
package calc

import "sort"

// Sum returns the sum of all numbers. The sum of an empty slice is 0.
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Min returns the smallest number in nums. The second return value is false
// when nums is empty, in which case the first return value is 0.
func Min(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	min := nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
	}
	return min, true
}

// Max returns the largest number in nums. The second return value is false
// when nums is empty, in which case the first return value is 0.
func Max(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	max := nums[0]
	for _, n := range nums[1:] {
		if n > max {
			max = n
		}
	}
	return max, true
}

// Mean returns the arithmetic mean of nums. The second return value is false
// when nums is empty, in which case the first return value is 0.
func Mean(nums []int) (float64, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	return float64(Sum(nums)) / float64(len(nums)), true
}

// Median returns the median of nums. For an even-length slice, it is the
// mean of the two middle values. The second return value is false when nums
// is empty, in which case the first return value is 0. Median does not
// mutate nums.
func Median(nums []int) (float64, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	sorted := append([]int(nil), nums...)
	sort.Ints(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return float64(sorted[mid]), true
	}
	return float64(sorted[mid-1]+sorted[mid]) / 2, true
}

// Summary reports basic descriptive statistics for a slice of ints. Add a
// field here and populate it in Summarize to extend the set of statistics.
type Summary struct {
	Count  int
	Sum    int
	Min    int
	Max    int
	Mean   float64
	Median float64
}

// Summarize computes a Summary for nums. The second return value is false
// when nums is empty, in which case the returned Summary is the zero value.
func Summarize(nums []int) (Summary, bool) {
	if len(nums) == 0 {
		return Summary{}, false
	}

	min, _ := Min(nums)
	max, _ := Max(nums)
	mean, _ := Mean(nums)
	median, _ := Median(nums)

	return Summary{
		Count:  len(nums),
		Sum:    Sum(nums),
		Min:    min,
		Max:    max,
		Mean:   mean,
		Median: median,
	}, true
}
