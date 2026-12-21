package main

import (
	"testing"
)

// ==================== Тесты generateRandomElements ====================

func TestGenerateRandomElements(t *testing.T) {
	t.Run("size equals 0 returns empty slice", func(t *testing.T) {
		result := generateRandomElements(0)
		if len(result) != 0 {
			t.Errorf("expected empty slice, got length %d", len(result))
		}
	})

	t.Run("negative size returns empty slice", func(t *testing.T) {
		result := generateRandomElements(-5)
		if len(result) != 0 {
			t.Errorf("expected empty slice for negative size, got length %d", len(result))
		}
	})

	t.Run("size equals 1 returns slice of length 1", func(t *testing.T) {
		result := generateRandomElements(1)
		if len(result) != 1 {
			t.Errorf("expected length 1, got %d", len(result))
		}
	})

	t.Run("positive size returns slice of correct length", func(t *testing.T) {
		size := 100
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("expected length %d, got %d", size, len(result))
		}
	})

	t.Run("large size returns slice of correct length", func(t *testing.T) {
		size := 10000
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("expected length %d, got %d", size, len(result))
		}
	})
}

// ==================== Тесты maximum ====================

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "empty slice",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "nil slice",
			input:    nil,
			expected: 0,
		},
		{
			name:     "single element",
			input:    []int{42},
			expected: 42,
		},
		{
			name:     "single negative element",
			input:    []int{-10},
			expected: -10,
		},
		{
			name:     "max at the beginning",
			input:    []int{100, 5, 3, 1, 0},
			expected: 100,
		},
		{
			name:     "max at the end",
			input:    []int{1, 2, 3, 4, 99},
			expected: 99,
		},
		{
			name:     "max in the middle",
			input:    []int{1, 2, 50, 3, 4},
			expected: 50,
		},
		{
			name:     "all elements are the same",
			input:    []int{7, 7, 7, 7},
			expected: 7,
		},
		{
			name:     "all negative elements",
			input:    []int{-5, -1, -10, -3},
			expected: -1,
		},
		{
			name:     "mixed positive and negative",
			input:    []int{-100, 0, 50, -50, 25},
			expected: 50,
		},
		{
			name:     "two elements",
			input:    []int{10, 20},
			expected: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d; want %d", tt.input, result, tt.expected)
			}
		})
	}
}

// ==================== Тесты maxChunks ====================

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "empty slice",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "nil slice",
			input:    nil,
			expected: 0,
		},
		{
			name:     "single element",
			input:    []int{42},
			expected: 42,
		},
		{
			name:     "fewer than 8 elements",
			input:    []int{5, 3, 9, 1},
			expected: 9,
		},
		{
			name:     "exactly 8 elements",
			input:    []int{1, 5, 3, 9, 2, 7, 4, 6},
			expected: 9,
		},
		{
			name:     "16 elements (2 per chunk)",
			input:    []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
			expected: 16,
		},
		{
			name:     "large slice with max in the middle",
			input:    makeLargeSliceWithMax(800, 500),
			expected: 500,
		},
		{
			name:     "all elements are the same",
			input:    []int{5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5},
			expected: 5,
		},
		{
			name:     "all negative elements",
			input:    []int{-10, -5, -20, -1, -3, -8, -2, -7, -4, -6, -9, -11, -15, -12, -13, -14},
			expected: -1,
		},
		{
			name:     "max is the last element",
			input:    []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 100},
			expected: 100,
		},
		{
			name:     "max is the first element",
			input:    []int{100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.input)
			if result != tt.expected {
				t.Errorf("maxChunks(%v) = %d; want %d", tt.input, result, tt.expected)
			}
		})
	}
}

// makeLargeSliceWithMax создаёт слайс заданного размера с максимальным значением maxVal.
func makeLargeSliceWithMax(size, maxVal int) []int {
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = i % maxVal
	}
	// Гарантируем, что maxVal присутствует в слайсе
	slice[size/2] = maxVal
	return slice
}

// ==================== Тест на согласованность maximum и maxChunks ====================

func TestMaxChunksMatchesMaximum(t *testing.T) {
	sizes := []int{8, 16, 80, 800, 8000}
	for _, size := range sizes {
		data := generateRandomElements(size)
		expected := maximum(data)
		result := maxChunks(data)
		if result != expected {
			t.Errorf("for size %d: maxChunks returned %d, but maximum returned %d",
				size, result, expected)
		}
	}
}
