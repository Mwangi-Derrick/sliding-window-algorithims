package fixed


func MaxSum(array []int, b int) int {
	n := len(array)
	if n == 0 {
		return 0
	}
  // calculate sum of first window of size b
 windowSum := sum(array[:b])
	maxSum := windowSum
    
	// slide the window from start(index n) to end in array
	for i := b; i < n; i++ {
		windowSum += array[i] - array[i-b]
		maxSum = max(maxSum, windowSum)
	}

	return maxSum
}

func sum(array []int) int {
	total := 0
	for _, v := range array {
		total += v
	}
	return total
}