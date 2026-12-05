package dynamic

import ("math")


func MaxSubArraySum(target int, array []int) int {
	n := len(array)
	left, right := 0, 0
	currentSum := 0
	minLength := math.MaxInt32
    // if right iis less than array length, it means there are still elements to process in the array. We add the current element to the current sum and check if it meets or exceeds the target. If it does, we update the minimum length of the subarray and subtract the leftmost element from the current sum, moving the left pointer to the right. This process continues until we have processed all elements in the array.
	for right < n {
		currentSum += array[right]
        // check if current sum is greater than or equal to target
		// if it is, we update the minimum length of the subarray and subtract the leftmost element from the current sum, moving the left pointer to the right. This process continues until we have processed all elements in the array.
		// while current sum is greater than or equal to target, we update the minimum length of the subarray and subtract the leftmost element from the current sum, moving the left pointer to the right. This process continues until we have processed all elements in the array.
		// if current sum is greater than or equal to target, we update the minimum length of the subarray and subtract the leftmost element from the current sum, moving the left pointer to the right. This process continues until we have processed all elements in the array.
		for currentSum >= target {
			minLength = min(minLength, right-left+1)
			currentSum -= array[left]
			left++
		}
		right++
	}

	if minLength == math.MaxInt32 {
		return -1 // No valid subarray found
	}
	return minLength
}