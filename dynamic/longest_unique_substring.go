package dynamic

// for in range in Go
/// for index, value := range collection
/// for Python: range(start, stop, step)

func lengthOfLongestSubstring(s string) int {
	lastSeen := make(map[rune]int)
	left, maxLength := 0, 0
	runes := []rune(s)
	// right is index, char is value at that index
	for right, char := range runes {
		/*
		
How the Window Shifts

• Old right becomes lastIndex: Every position right visits gets saved in the map. When you hit a duplicate later, lastIndex pulls up that old right position where the first copy was recorded.
• left jumps to lastIndex + 1: Moving left right past that old duplicate kicks the first copy out of the window.
• New right enters cleanly: Because the old copy is now outside the window (to the left of left), the character at the current right index can safely join the new window without any duplicates.

Why lastIndex >= left Matters

Sometimes lastIndex points to an old right index that was already kicked out in an earlier jump (lastIndex < left). The idx >= left check stops left from accidentally jumping backward into discarded characters.
		*/
		if lastIndex, found := lastSeen[char]; found && lastIndex >= left {
			left = lastIndex + 1
		}
		lastSeen[char] = right
		maxLength = max(maxLength, right-left+1)
	}
	return maxLength
}