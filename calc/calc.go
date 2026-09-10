// Package calc provides small, pure arithmetic helpers.
package calc

// Sum returns the sum of all numbers. The sum of an empty slice is 0.
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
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

// Mean returns the arithmetic mean of nums. The second return value is false
// when nums is empty, in which case the first return value is 0.
func Mean(nums []int) (float64, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	return float64(Sum(nums)) / float64(len(nums)), true
}
