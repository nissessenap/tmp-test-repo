package calc

// Summary reports basic descriptive statistics for a slice of ints.
//
// To add a new statistic, add a field here and set it in Summarize.
type Summary struct {
	Count  int
	Sum    int
	Min    int
	Max    int
	Mean   float64
	Median float64
}

// Summarize computes a Summary for nums. If nums is empty, Summary is the
// zero value; callers should check Count before trusting the other fields,
// since Min, Max, Mean, and Median are otherwise indistinguishable from
// real statistics that happen to be zero.
func Summarize(nums []int) Summary {
	if len(nums) == 0 {
		return Summary{}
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
	}
}
