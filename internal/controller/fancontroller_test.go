package controller

import (
	"math"
	"math/rand"
	"sort"
	"testing"

	"github.com/ivanvc/fw-fanctrl/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestInterpolateSpeed_BelowLowest(t *testing.T) {
	t.Parallel()
	curve := []config.SpeedPoint{
		{Temp: 40, Speed: 20},
		{Temp: 60, Speed: 50},
		{Temp: 80, Speed: 100},
	}
	assert.Equal(t, 20, interpolateSpeed(curve, 30))
	assert.Equal(t, 20, interpolateSpeed(curve, 40))
}

func TestInterpolateSpeed_AboveHighest(t *testing.T) {
	t.Parallel()
	curve := []config.SpeedPoint{
		{Temp: 40, Speed: 20},
		{Temp: 60, Speed: 50},
		{Temp: 80, Speed: 100},
	}
	assert.Equal(t, 100, interpolateSpeed(curve, 90))
	assert.Equal(t, 100, interpolateSpeed(curve, 80))
}

func TestInterpolateSpeed_LinearInterpolation(t *testing.T) {
	t.Parallel()
	curve := []config.SpeedPoint{
		{Temp: 40, Speed: 20},
		{Temp: 60, Speed: 50},
		{Temp: 80, Speed: 100},
	}
	// Midpoint between (40,20) and (60,50): temp=50 → speed=35
	assert.Equal(t, 35, interpolateSpeed(curve, 50))
	// Midpoint between (60,50) and (80,100): temp=70 → speed=75
	assert.Equal(t, 75, interpolateSpeed(curve, 70))
}

func TestInterpolateSpeed_TruncatesToInt(t *testing.T) {
	t.Parallel()
	curve := []config.SpeedPoint{
		{Temp: 0, Speed: 0},
		{Temp: 10, Speed: 3},
	}
	// temp=1 → ratio=0.1, speed=0.3 → truncated to 0
	assert.Equal(t, 0, interpolateSpeed(curve, 1))
	// temp=5 → ratio=0.5, speed=1.5 → truncated to 1
	assert.Equal(t, 1, interpolateSpeed(curve, 5))
}

func TestInterpolateSpeed_EmptyCurve(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 0, interpolateSpeed(nil, 50))
	assert.Equal(t, 0, interpolateSpeed([]config.SpeedPoint{}, 50))
}

func TestInterpolateSpeed_SinglePoint(t *testing.T) {
	t.Parallel()
	curve := []config.SpeedPoint{{Temp: 50, Speed: 42}}
	assert.Equal(t, 42, interpolateSpeed(curve, 30))
	assert.Equal(t, 42, interpolateSpeed(curve, 50))
	assert.Equal(t, 42, interpolateSpeed(curve, 70))
}

func TestComputeEffectiveTemp_ReturnsMin(t *testing.T) {
	t.Parallel()
	assert.InDelta(t, 30.0, computeEffectiveTemp(30, 50), 0.0001)
	assert.InDelta(t, 30.0, computeEffectiveTemp(50, 30), 0.0001)
	assert.InDelta(t, 45.0, computeEffectiveTemp(45, 45), 0.0001)
}

func TestComputeEffectiveTemp_ZeroValues(t *testing.T) {
	t.Parallel()
	assert.InDelta(t, 0.0, computeEffectiveTemp(0, 50), 0.0001)
	assert.InDelta(t, 0.0, computeEffectiveTemp(50, 0), 0.0001)
	assert.InDelta(t, 0.0, computeEffectiveTemp(0, 0), 0.0001)
}

// Feature: go-rewrite, Property 8: Effective Temperature is Minimum
// For any current temp and moving average (both ≥ 0), effective temp equals min(movingAvg, currentTemp).
// **Validates: Requirements 5.4**
func TestComputeEffectiveTemp_Property8_IsMinimum(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(42))
	const iterations = 200

	for i := 0; i < iterations; i++ {
		currentTemp := rng.Float64() * 150 // 0 to 150°C range
		movingAvg := rng.Float64() * 150

		result := computeEffectiveTemp(currentTemp, movingAvg)
		expected := math.Min(movingAvg, currentTemp)

		assert.InDelta(t, expected, result, 0.0001,
			"iteration %d: computeEffectiveTemp(%f, %f) should equal min(%f, %f) = %f, got %f",
			i, currentTemp, movingAvg, movingAvg, currentTemp, expected, result)
	}
}

// Feature: go-rewrite, Property 9: Linear Interpolation Correctness
// **Validates: Requirements 5.5, 5.6, 5.7**
func TestProperty9_LinearInterpolationCorrectness(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(42))
	const iterations = 200

	for i := 0; i < iterations; i++ {
		// Generate a random sorted speed curve with 1 to 10 points.
		numPoints := rng.Intn(10) + 1
		curve := make([]config.SpeedPoint, numPoints)
		for j := 0; j < numPoints; j++ {
			curve[j] = config.SpeedPoint{
				Temp:  rng.Float64()*200 - 50, // range: -50 to 150
				Speed: rng.Intn(101),          // range: 0 to 100
			}
		}
		// Sort by ascending temperature.
		sort.Slice(curve, func(a, b int) bool {
			return curve[a].Temp < curve[b].Temp
		})
		// Deduplicate temperatures to avoid division by zero in interpolation.
		deduplicated := []config.SpeedPoint{curve[0]}
		for j := 1; j < len(curve); j++ {
			if curve[j].Temp != deduplicated[len(deduplicated)-1].Temp {
				deduplicated = append(deduplicated, curve[j])
			}
		}
		curve = deduplicated

		// Generate a random effective temperature.
		effectiveTemp := rng.Float64()*300 - 100 // range: -100 to 200

		result := interpolateSpeed(curve, effectiveTemp)

		if len(curve) == 1 {
			// Single point: always returns that point's speed.
			assert.Equal(t, curve[0].Speed, result,
				"iteration %d: single-point curve should always return that point's speed (temp=%f)", i, effectiveTemp)
			continue
		}

		lowestTemp := curve[0].Temp
		highestTemp := curve[len(curve)-1].Temp

		switch {
		case effectiveTemp <= lowestTemp:
			// Below or at lowest → lowest speed.
			assert.Equal(t, curve[0].Speed, result,
				"iteration %d: temp %f <= lowest %f should give lowest speed %d, got %d",
				i, effectiveTemp, lowestTemp, curve[0].Speed, result)
		case effectiveTemp >= highestTemp:
			// Above or at highest → highest speed.
			assert.Equal(t, curve[len(curve)-1].Speed, result,
				"iteration %d: temp %f >= highest %f should give highest speed %d, got %d",
				i, effectiveTemp, highestTemp, curve[len(curve)-1].Speed, result)
		default:
			// Between two points → linear interpolation truncated to int.
			// Find the bracketing points.
			var lo, hi config.SpeedPoint
			for j := 1; j < len(curve); j++ {
				if effectiveTemp <= curve[j].Temp {
					lo = curve[j-1]
					hi = curve[j]
					break
				}
			}
			ratio := (effectiveTemp - lo.Temp) / (hi.Temp - lo.Temp)
			expected := int(float64(lo.Speed) + ratio*float64(hi.Speed-lo.Speed))
			assert.Equal(t, expected, result,
				"iteration %d: temp %f between (%f,%d) and (%f,%d) should interpolate to %d, got %d",
				i, effectiveTemp, lo.Temp, lo.Speed, hi.Temp, hi.Speed, expected, result)
		}
	}
}
