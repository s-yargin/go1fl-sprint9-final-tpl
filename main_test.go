package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{name: "negeative size", size: -5, wantLen: 0},
		{name: "zero size", size: 0, wantLen: 0},
		{name: "one element", size: 1, wantLen: 1},
		{name: "many elemens", size: 100, wantLen: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			// нет смысла дальше проверять элементы при неверной длине
			require.Len(t, got, tt.wantLen)

			for _, v := range got {
				assert.GreaterOrEqual(t, v, 0)
			}
		})
	}
}

func TestMaximumAndMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{12}, want: 12},
		{name: "shorter than CHUNKS with negative", data: []int{-10, -3, -50}, want: -3},
		{name: "exact CHUNKS elements", data: []int{3, 1, 8, 4, 2, 7, 5, 6}, want: 8},
		{name: "tail with non-divisible length", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 99}, want: 99},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, maximum(tt.data))
			assert.Equal(t, tt.want, maxChunks(tt.data))
		})
	}
}
