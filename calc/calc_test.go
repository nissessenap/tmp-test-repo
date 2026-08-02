package calc

import "testing"

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "empty", nums: []int{}, want: 0},
		{name: "nil", nums: nil, want: 0},
		{name: "single", nums: []int{7}, want: 7},
		{name: "several", nums: []int{1, 2, 3, 4}, want: 10},
		{name: "negatives", nums: []int{-5, 5, -2}, want: -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.nums); got != tt.want {
				t.Errorf("Sum(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		want   int
		wantOK bool
	}{
		{name: "empty", nums: []int{}, want: 0, wantOK: false},
		{name: "nil", nums: nil, want: 0, wantOK: false},
		{name: "single", nums: []int{7}, want: 7, wantOK: true},
		{name: "first is largest", nums: []int{9, 1, 3}, want: 9, wantOK: true},
		{name: "last is largest", nums: []int{1, 3, 9}, want: 9, wantOK: true},
		{name: "all negative", nums: []int{-4, -9, -1}, want: -1, wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Max(tt.nums)
			if ok != tt.wantOK {
				t.Fatalf("Max(%v) ok = %v, want %v", tt.nums, ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("Max(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}

func TestMin(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		want   int
		wantOK bool
	}{
		{name: "empty", nums: []int{}, want: 0, wantOK: false},
		{name: "nil", nums: nil, want: 0, wantOK: false},
		{name: "single", nums: []int{7}, want: 7, wantOK: true},
		{name: "first is smallest", nums: []int{1, 3, 9}, want: 1, wantOK: true},
		{name: "last is smallest", nums: []int{9, 3, 1}, want: 1, wantOK: true},
		{name: "all negative", nums: []int{-4, -9, -1}, want: -9, wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Min(tt.nums)
			if ok != tt.wantOK {
				t.Fatalf("Min(%v) ok = %v, want %v", tt.nums, ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("Min(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}

func TestMean(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		want   float64
		wantOK bool
	}{
		{name: "empty", nums: []int{}, want: 0, wantOK: false},
		{name: "nil", nums: nil, want: 0, wantOK: false},
		{name: "single", nums: []int{7}, want: 7, wantOK: true},
		{name: "even split", nums: []int{2, 4}, want: 3, wantOK: true},
		{name: "fractional", nums: []int{1, 2}, want: 1.5, wantOK: true},
		{name: "negatives", nums: []int{-2, 2}, want: 0, wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Mean(tt.nums)
			if ok != tt.wantOK {
				t.Fatalf("Mean(%v) ok = %v, want %v", tt.nums, ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("Mean(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}

func TestMedian(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		want   float64
		wantOK bool
	}{
		{name: "empty", nums: []int{}, want: 0, wantOK: false},
		{name: "nil", nums: nil, want: 0, wantOK: false},
		{name: "single", nums: []int{7}, want: 7, wantOK: true},
		{name: "odd sorted", nums: []int{1, 2, 3}, want: 2, wantOK: true},
		{name: "odd unsorted", nums: []int{3, 1, 2}, want: 2, wantOK: true},
		{name: "even sorted", nums: []int{1, 2, 3, 4}, want: 2.5, wantOK: true},
		{name: "even unsorted", nums: []int{4, 1, 3, 2}, want: 2.5, wantOK: true},
		{name: "does not mutate input", nums: []int{3, 1, 2}, want: 2, wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]int(nil), tt.nums...)
			got, ok := Median(tt.nums)
			if ok != tt.wantOK {
				t.Fatalf("Median(%v) ok = %v, want %v", tt.nums, ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("Median(%v) = %v, want %v", tt.nums, got, tt.want)
			}
			for i := range tt.nums {
				if tt.nums[i] != original[i] {
					t.Errorf("Median mutated input: got %v, want %v", tt.nums, original)
				}
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		want   Summary
		wantOK bool
	}{
		{name: "empty", nums: []int{}, want: Summary{}, wantOK: false},
		{name: "nil", nums: nil, want: Summary{}, wantOK: false},
		{
			name: "several",
			nums: []int{3, 1, 4, 1, 5, 9, 2, 6},
			want: Summary{
				Count:  8,
				Sum:    31,
				Min:    1,
				Max:    9,
				Mean:   3.875,
				Median: 3.5,
			},
			wantOK: true,
		},
		{
			name: "single",
			nums: []int{7},
			want: Summary{
				Count:  1,
				Sum:    7,
				Min:    7,
				Max:    7,
				Mean:   7,
				Median: 7,
			},
			wantOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Summarize(tt.nums)
			if ok != tt.wantOK {
				t.Fatalf("Summarize(%v) ok = %v, want %v", tt.nums, ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("Summarize(%v) = %+v, want %+v", tt.nums, got, tt.want)
			}
		})
	}
}
