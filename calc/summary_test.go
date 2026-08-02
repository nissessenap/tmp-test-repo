package calc

import "testing"

func TestSummarize(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want Summary
	}{
		{
			name: "empty",
			nums: []int{},
			want: Summary{},
		},
		{
			name: "nil",
			nums: nil,
			want: Summary{},
		},
		{
			name: "single",
			nums: []int{7},
			want: Summary{Count: 1, Sum: 7, Min: 7, Max: 7, Mean: 7, Median: 7},
		},
		{
			name: "odd length",
			nums: []int{3, 1, 4, 1, 5},
			want: Summary{Count: 5, Sum: 14, Min: 1, Max: 5, Mean: 2.8, Median: 3},
		},
		{
			name: "even length",
			nums: []int{1, 2, 3, 4},
			want: Summary{Count: 4, Sum: 10, Min: 1, Max: 4, Mean: 2.5, Median: 2.5},
		},
		{
			name: "negatives",
			nums: []int{-5, 5, -2},
			want: Summary{Count: 3, Sum: -2, Min: -5, Max: 5, Mean: -2.0 / 3.0, Median: -2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Summarize(tt.nums); got != tt.want {
				t.Errorf("Summarize(%v) = %+v, want %+v", tt.nums, got, tt.want)
			}
		})
	}
}
