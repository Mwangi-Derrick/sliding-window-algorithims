package fixed

// import (
// 	"fmt"
// )

// MovingAverage calculates the moving average of a fixed-size sliding window.
type MovingAverage struct {
	window []float64
	size   int
	sum    float64
	count  int
	head   int
}

// NewMovingAverage initializes a new MovingAverage with the given window size.
func NewMovingAverage(size int) *MovingAverage {
	if size <= 0 {
		panic("window size must be greater than 0")
	}
	return &MovingAverage{
		window: make([]float64, size),
		size:   size,
	}
}

// Next adds a new value to the window and returns the updated moving average.
func (ma *MovingAverage) Next(val float64) float64 {
	// If the window is full, subtract the oldest value from the running sum.
	if ma.count == ma.size {
		ma.sum -= ma.window[ma.head]
	} else {
		ma.count++
	}

	// Insert the new value and update the sum.
	ma.window[ma.head] = val
	ma.sum += val

	// Advance the circular pointer.
	ma.head = (ma.head + 1) % ma.size

	return ma.sum / float64(ma.count)
}

// func main() {
// 	// Create a moving average with a window size of 3.
// 	ma := NewMovingAverage(3)

// 	stream := []float64{10, 20, 30, 40, 50}
// 	for _, num := range stream {
// 		avg := ma.Next(num)
// 		fmt.Printf("Added: %.0f | Current Average: %.2f\n", num, avg)
// 	}
// }
