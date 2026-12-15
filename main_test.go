package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "negative size", size: -1},
		{name: "zero size", size: 0},
		{name: "one element", size: 1},
		{name: "several elements", size: 20},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := generateRandomElements(test.size)
			if len(data) != max(test.size, 0) {
				t.Fatalf("got length %d, want %d", len(data), max(test.size, 0))
			}
			for _, value := range data {
				if value <= 0 {
					t.Errorf("generated non-positive value %d", value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{7}, want: 7},
		{name: "maximum at beginning", data: []int{9, 2, 4}, want: 9},
		{name: "maximum at end", data: []int{2, 4, 9}, want: 9},
		{name: "negative values", data: []int{-5, -2, -8}, want: -2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maximum(test.data); got != test.want {
				t.Errorf("maximum(%v) = %d, want %d", test.data, got, test.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "empty", want: 0},
		{name: "fewer elements than chunks", data: []int{2, 10, 4}, want: 10},
		{name: "uneven chunks", data: []int{1, 4, 2, 12, 3, 5, 6, 7, 8}, want: 12},
		{name: "maximum in last chunk", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 30}, want: 30},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maxChunks(test.data); got != test.want {
				t.Errorf("maxChunks(%v) = %d, want %d", test.data, got, test.want)
			}
		})
	}
}
