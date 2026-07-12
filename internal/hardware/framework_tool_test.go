package hardware

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Feature: go-rewrite, Property 5: Temperature Parsing Extracts Maximum Non-Zero Value
// For any string containing one or more temperature lines matching the pattern
// `:\s*(\d+)\sC`, the parsed temperature equals the highest non-zero integer value
// present. If all values are zero or no matches exist, the result is 50 (safety fallback).
// **Validates: Requirements 4.1, 4.2, 4.3**

func TestProperty5_TemperatureParsingMaxExtraction(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(42))

	for i := range 200 {
		// Generate a random number of temperature lines (1 to 10).
		numLines := rng.Intn(10) + 1
		values := make([]int, numLines)
		var maxVal int

		for j := range numLines {
			// Generate temperature values between 0 and 120.
			val := rng.Intn(121)
			values[j] = val
			if val > maxVal {
				maxVal = val
			}
		}

		// Build output string with temperature lines matching `:\s*(\d+)\sC` pattern.
		var lines []string
		for _, val := range values {
			// Vary whitespace between `:` and the number (1-3 spaces).
			spaces := strings.Repeat(" ", rng.Intn(3)+1)
			line := fmt.Sprintf("CPU temp:%s%d C", spaces, val)
			lines = append(lines, line)
		}

		// Add some random non-matching lines for noise.
		noiseCount := rng.Intn(3)
		for range noiseCount {
			lines = append(lines, fmt.Sprintf("some other output line %d", rng.Intn(1000)))
		}

		// Shuffle lines to randomize order.
		rng.Shuffle(len(lines), func(a, b int) {
			lines[a], lines[b] = lines[b], lines[a]
		})

		output := strings.Join(lines, "\n")
		got := ParseTemperature(output)

		// Expected: highest non-zero value, or 50 if all are zero.
		var expected float64
		if maxVal == 0 {
			expected = 50
		} else {
			expected = float64(maxVal)
		}

		assert.InDelta(t, expected, got, 0,
			"iteration %d: values=%v expected=%v got=%v",
			i, values, expected, got)
	}
}

// Feature: go-rewrite, Property 5: Temperature Parsing - No Matches Fallback
// **Validates: Requirements 4.3**
//
// If the output string contains no lines matching the temperature pattern,
// ParseTemperature returns 50 (safety fallback).
func TestProperty5_NoMatchesFallback(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(99))

	for i := range 100 {
		// Generate random strings that do NOT match `:\s*(\d+)\sC`.
		numLines := rng.Intn(5) + 1
		var lines []string
		for range numLines {
			// Generate lines that won't match the pattern.
			choices := []string{
				fmt.Sprintf("temperature is %d degrees", rng.Intn(100)),
				fmt.Sprintf("fan speed: %d rpm", rng.Intn(5000)),
				fmt.Sprintf("voltage: %d.%d V", rng.Intn(5), rng.Intn(10)),
				"no data available",
				"",
			}
			lines = append(lines, choices[rng.Intn(len(choices))])
		}

		output := strings.Join(lines, "\n")
		got := ParseTemperature(output)

		require.InDelta(t, float64(50), got, 0,
			"iteration %d: non-matching output should return 50, got %v", i, got)
	}
}

// Feature: go-rewrite, Property 5: Temperature Parsing - All Zeros Fallback
// **Validates: Requirements 4.3**
//
// If all matched temperature values are zero, ParseTemperature returns 50.
func TestProperty5_AllZerosFallback(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(77))

	for i := range 100 {
		// Generate lines with only zero temperatures.
		numLines := rng.Intn(5) + 1
		var lines []string
		for range numLines {
			spaces := strings.Repeat(" ", rng.Intn(3)+1)
			lines = append(lines, fmt.Sprintf("sensor:%s0 C", spaces))
		}

		output := strings.Join(lines, "\n")
		got := ParseTemperature(output)

		require.InDelta(t, float64(50), got, 0,
			"iteration %d: all-zero temperatures should return 50, got %v", i, got)
	}
}

// Feature: go-rewrite, Property 5: Temperature Parsing - Single Value
// **Validates: Requirements 4.1, 4.2**
//
// A single non-zero temperature value is returned directly.
func TestProperty5_SingleValue(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(55))

	for i := range 100 {
		// Generate a single non-zero value.
		val := rng.Intn(120) + 1 // 1 to 120
		output := fmt.Sprintf("CPU temp: %d C", val)
		got := ParseTemperature(output)

		require.InDelta(t, float64(val), got, 0,
			"iteration %d: single value %d should be returned directly", i, val)
	}
}
