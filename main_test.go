package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{name: "positive size", size: 10, want: 10},
		{name: "zero size", size: 0, want: 0},
		{name: "negative size", size: -5, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Fatalf("len(result) = %d, want %d", len(got), tt.want)
			}

			for i, value := range got {
				if value <= 0 {
					t.Errorf("result[%d] = %d; want a positive number", i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		elements []int
		want     int
	}{
		{name: "nil slice", elements: nil, want: 0},
		{name: "empty slice", elements: []int{}, want: 0},
		{name: "one element", elements: []int{5}, want: 5},
		{name: "maximum in middle", elements: []int{1, 9, 3, 2}, want: 9},
		{name: "maximum at beginning", elements: []int{10, 5, 3}, want: 10},
		{name: "maximum at end", elements: []int{1, 2, 3, 10}, want: 10},
		{name: "negative values", elements: []int{-5, -2, -10}, want: -2},
		{name: "equal values", elements: []int{7, 7, 7}, want: 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.elements); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.elements, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		elements []int
		want     int
	}{
		{name: "nil slice", elements: nil, want: 0},
		{name: "empty slice", elements: []int{}, want: 0},
		{name: "one element", elements: []int{5}, want: 5},
		{name: "fewer than eight elements", elements: []int{1, 9, 3}, want: 9},
		{name: "exactly eight elements", elements: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "nine elements", elements: []int{1, 15, 3, 4, 5, 6, 7, 8, 9}, want: 15},
		{name: "maximum in remainder", elements: []int{1, 2, 3, 4, 5, 6, 7, 8, 100}, want: 100},
		{name: "negative values", elements: []int{-5, -2, -10, -7, -8, -9, -3, -4}, want: -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.elements); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.elements, got, tt.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	elements := generateRandomElements(100_003)

	singleResult := maximum(elements)
	parallelResult := maxChunks(elements)

	if singleResult != parallelResult {
		t.Fatalf("maximum() = %d, maxChunks() = %d", singleResult, parallelResult)
	}
}
