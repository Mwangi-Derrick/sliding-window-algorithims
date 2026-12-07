package dynamic

import "testing"

func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		s        string
		expected int
	}{
		{s: "abcabcbb", expected: 3},
		{s: "bbbbb", expected: 1},
		{s: "pwwkew", expected: 3},
		{s: "", expected: 0},
		{s: "abcdef", expected: 6},
	}

	for _, test := range tests {
		result := lengthOfLongestSubstring(test.s)
		if result != test.expected {
			t.Errorf("lengthOfLongestSubstring(%q) = %d; expected %d", test.s, result, test.expected)
		}
	}
}
