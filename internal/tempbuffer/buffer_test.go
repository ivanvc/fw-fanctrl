package tempbuffer

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Feature: go-rewrite, Property 6: Temperature Buffer Size Invariant
// For any sequence of append operations, buffer contains at most 100 entries
// and they are the most recent values.
// **Validates: Requirements 5.1**

func TestBufferSizeInvariant(t *testing.T) {
	t.Parallel()

	const iterations = 200

	rng := rand.New(rand.NewSource(42))

	for i := range iterations {
		appendCount := rng.Intn(501) // 0 to 500 appends
		buf := New()

		// Track the values we append so we can verify recency.
		appended := make([]float64, 0, appendCount)

		for j := range appendCount {
			temp := rng.Float64()*100 + float64(j)*0.001 // unique-ish values
			buf.Append(temp)
			appended = append(appended, temp)
		}

		// Invariant 1: buffer count is at most 100
		require.LessOrEqual(t, buf.count, bufferSize,
			"iteration %d: buffer count %d exceeds max size %d after %d appends",
			i, buf.count, bufferSize, appendCount)

		// Invariant 2: buffer count equals min(appendCount, 100)
		expectedCount := appendCount
		if expectedCount > bufferSize {
			expectedCount = bufferSize
		}
		require.Equal(t, expectedCount, buf.count,
			"iteration %d: expected count %d, got %d after %d appends",
			i, expectedCount, buf.count, appendCount)

		// Invariant 3: the entries in the buffer are the most recent values
		if appendCount == 0 {
			continue
		}

		// Extract buffer contents in order from oldest to newest.
		actual := make([]float64, buf.count)
		for k := range buf.count {
			// Walk from oldest to newest: start at (head - count + bufferSize) % bufferSize
			idx := (buf.head - buf.count + k + bufferSize) % bufferSize
			actual[k] = buf.data[idx]
		}

		// The most recent `expectedCount` values from appended.
		expected := appended[len(appended)-expectedCount:]

		assert.Equal(t, expected, actual,
			"iteration %d: buffer entries don't match most recent %d appended values",
			i, expectedCount)
	}
}

// Feature: go-rewrite, Property 7: Moving Average Correctness
// **Validates: Requirements 5.2, 5.3**
//
// For any buffer with at least one non-zero entry and interval n (1 ≤ n ≤ 100),
// moving average equals arithmetic mean of non-zero entries in the window;
// returns 0 if all entries in window are zero.
func TestProperty7_MovingAverageCorrectness(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(42))

	for i := range 100 {
		// Generate a random number of entries (1 to 200) with a mix of zero and non-zero values.
		numEntries := rng.Intn(200) + 1
		entries := make([]float64, numEntries)
		for j := range numEntries {
			if rng.Float64() < 0.3 {
				entries[j] = 0
			} else {
				entries[j] = rng.Float64()*100 + 1 // non-zero values between 1 and 101
			}
		}

		// Generate a random interval in [1, 100].
		interval := rng.Intn(100) + 1

		// Build the buffer by appending all entries.
		buf := New()
		for _, e := range entries {
			buf.Append(e)
		}

		got := buf.MovingAverage(interval)

		// Compute expected: arithmetic mean of non-zero entries in the window.
		// The window is the most recent min(interval, storedCount) entries.
		storedCount := len(entries)
		if storedCount > bufferSize {
			storedCount = bufferSize
		}

		windowSize := interval
		if windowSize > storedCount {
			windowSize = storedCount
		}

		// Get the stored entries (most recent bufferSize values).
		var stored []float64
		if len(entries) <= bufferSize {
			stored = entries
		} else {
			stored = entries[len(entries)-bufferSize:]
		}

		// The window is the last windowSize entries of the stored entries.
		window := stored[len(stored)-windowSize:]

		var sum float64
		var nonZeroCount int
		for _, v := range window {
			if v != 0 {
				sum += v
				nonZeroCount++
			}
		}

		var expected float64
		if nonZeroCount == 0 {
			expected = 0
		} else {
			expected = sum / float64(nonZeroCount)
		}

		assert.InDelta(t, expected, got, 1e-9,
			"iteration %d: numEntries=%d interval=%d", i, numEntries, interval)
	}
}

// Feature: go-rewrite, Property 7: Moving Average Correctness (all zeros edge case)
// **Validates: Requirements 5.3**
//
// If all entries in the window are zero, the moving average returns 0.
func TestProperty7_MovingAverageAllZeros(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(99))

	for i := range 100 {
		// Generate a buffer with only zero entries.
		numEntries := rng.Intn(100) + 1
		buf := New()
		for range numEntries {
			buf.Append(0)
		}

		interval := rng.Intn(100) + 1
		got := buf.MovingAverage(interval)

		require.InDelta(t, float64(0), got, 0.0001,
			"iteration %d: all-zero buffer with %d entries and interval %d should return 0",
			i, numEntries, interval)
	}
}
