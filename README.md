# Sliding Window Algorithms

A Go implementation of sliding window algorithms for array processing, time-based rate limiting, and stream processing.

The goal of this project is to understand how sliding windows work at the algorithmic level, explore their time and space complexity, and investigate how they are applied in production systems.

## Overview

A sliding window maintains a range of elements or events while moving through a sequence or timeline.

Instead of repeatedly processing the entire range, the algorithm incrementally updates its state as elements enter and leave the window.

This technique is useful in:

- Array and string problems
- Rate limiting
- Event stream processing
- Rolling statistics
- Network traffic analysis
- Time-series aggregation

## Algorithms

### 1. Fixed-Size Sliding Window

Maintains a window of `k` elements over a sequence.

Example:

```text
Input:  [1, 2, 3, 4, 5, 6]
Window: 3

[1, 2, 3] 4 5 6
 1 [2, 3, 4] 5 6
 1 2 [3, 4, 5] 6
 1 2 3 [4, 5, 6]
```

Applications:

- Maximum or minimum subarray sums
- Moving averages
- Rolling statistics

### 2. Sliding Window Log

Tracks individual request timestamps within a time interval.

When a request arrives:

1. Remove expired timestamps.
2. Count the remaining requests.
3. Reject the request if the limit is reached.
4. Otherwise, record the request.

This provides an accurate sliding-window rate limit at the cost of storing individual events.

### 3. Sliding Window Counter

Combines the current and previous fixed-window counters to estimate the number of events in a rolling interval.

The previous window is weighted according to how much of it overlaps the current rolling window.

This reduces memory usage while introducing a small estimation error.

### 4. Bucketed Sliding Window

Divides a time interval into smaller buckets.

Each bucket stores an aggregate count rather than individual events.

This provides a configurable trade-off between memory usage, precision, and computational overhead.

## Project Structure

```text
.
├── fixed/          # Fixed-size array windows
├── log/            # Sliding Window Log
├── counter/        # Sliding Window Counter
├── bucket/         # Bucketed sliding window
├── internal/
│   └── clock/      # Clock abstraction for deterministic tests
├── cmd/
│   └── benchmark/  # Benchmark entry points
├── tests/          # Algorithm correctness tests
└── README.md
```

## Getting Started

Requirements:

- Go 1.27 or later

Clone the repository:

```bash
git clone https://github.com/Mwangi-Derrick/sliding-window-algorithms.git
cd sliding-window-algorithms
```

Run the tests:

```bash
go test ./...
```

Run benchmarks:

```bash
go test -bench=. -benchmem ./...
```

## Design Goals

- Implement each algorithm independently.
- Keep the core implementations simple and readable.
- Use deterministic time-based tests.
- Make algorithmic complexity explicit.
- Avoid unnecessary dependencies.
- Measure performance before introducing optimizations.

## Complexity

| Algorithm | Time Complexity | Space Complexity |
|---|---|---|
| Fixed-size window | O(n) | O(1) |
| Sliding Window Log | Amortized O(1) per request | O(r) |
| Sliding Window Counter | O(1) per request | O(1) |
| Bucketed window | O(1) per request | O(b) |

Where:

- `n` is the number of input elements.
- `r` is the number of requests retained in the active window.
- `b` is the number of time buckets.

Actual performance depends on the implementation and workload.

## Testing

The test suite will cover:

- Window boundaries
- Empty and invalid inputs
- Expired event removal
- Requests exactly at the time-window boundary
- Burst traffic
- Counter estimation
- Concurrent access
- Time progression using a controllable clock

## Benchmarks

Benchmarks will compare:

- Throughput
- Allocations
- Memory usage
- Accuracy under burst traffic
- Performance at different request rates

The objective is not simply to find the fastest implementation, but to understand the trade-offs between exactness, memory efficiency, and computational cost.

## Roadmap

- [ ] Fixed-size sliding window
- [ ] Sliding Window Log rate limiter
- [ ] Sliding Window Counter rate limiter
- [ ] Bucketed sliding window
- [ ] Deterministic clock abstraction
- [ ] Unit and boundary tests
- [ ] Concurrent implementations
- [ ] Benchmarks and profiling
- [ ] Burst-traffic simulation
- [ ] Documentation of algorithmic trade-offs

## References

- [Sliding Window Algorithm](https://en.wikipedia.org/wiki/Sliding_window_protocol)
- [Rate Limiting](https://en.wikipedia.org/wiki/Rate_limiting)

## License

MIT License
