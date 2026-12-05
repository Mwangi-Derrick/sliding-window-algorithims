package fixed

import "testing"


func TestMaxSum(t *testing.T) {
	tests := []struct {
		array    []int
		b        int
		expected int
	}{
		{array: []int{1, 2, 3, 4, 5}, b: 2, expected: 9},
		{array: []int{1, 2, 3, 4, 5}, b: 3, expected: 12},
		{array: []int{1, 2, 3, 4, 5}, b: 4, expected: 14},
		{array: []int{1, 2, 3, 4, 5}, b: 5, expected: 15},
		{array: []int{-1, -2, -3, -4, -5}, b: 2, expected: -3},
	}

	for _, test := range tests {
		result := MaxSum(test.array, test.b)
		if result != test.expected {
			t.Errorf("MaxSum(%v, %d) = %d; expected %d", test.array, test.b, result, test.expected)
		}
	}
}

