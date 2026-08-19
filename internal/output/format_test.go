package output

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Feature: go-rewrite, Property 10: JSON Output Format Validity
// For any command result (success or error), JSON formatting produces valid JSON
// with a "status" field of "success" or "error".
// Validates: Requirements 10.2, 10.4

func randomString(r *rand.Rand, maxLen int) string {
	length := r.Intn(maxLen + 1)
	chars := make([]byte, length)
	for i := range chars {
		chars[i] = byte(r.Intn(94) + 32) // #nosec G115 -- bounded to printable ASCII (32-125), cannot overflow byte
	}
	return string(chars)
}

func randomStringSlice(r *rand.Rand, maxLen int) []string {
	n := r.Intn(maxLen + 1)
	s := make([]string, n)
	for i := range s {
		s[i] = randomString(r, 20)
	}
	return s
}

func generateRandomResults(r *rand.Rand) []Result {
	return []Result{
		&StrategyChangeResult{
			StrategyName: randomString(r, 30),
			IsDefault:    r.Intn(2) == 1,
		},
		&StrategyResetResult{
			StrategyName: randomString(r, 30),
			IsDefault:    r.Intn(2) == 1,
		},
		&StatusResult{
			StrategyName:        randomString(r, 30),
			IsDefault:           r.Intn(2) == 1,
			Speed:               r.Intn(101),
			Temperature:         r.Float64() * 100,
			MovingAvgTemp:       r.Float64() * 100,
			EffectiveTemp:       r.Float64() * 100,
			Active:              r.Intn(2) == 1,
			DefaultStrategy:     randomString(r, 30),
			DischargingStrategy: randomString(r, 30),
		},
		&PrintActiveResult{
			Active: r.Intn(2) == 1,
		},
		&PrintCurrentResult{
			StrategyName: randomString(r, 30),
			IsDefault:    r.Intn(2) == 1,
		},
		&PrintListResult{
			Strategies: randomStringSlice(r, 10),
		},
		&PrintSpeedResult{
			Speed: r.Intn(101),
		},
		&ReloadResult{
			StrategyName: randomString(r, 30),
			IsDefault:    r.Intn(2) == 1,
		},
		&SetConfigResult{
			StrategyName:  randomString(r, 30),
			IsDefault:     r.Intn(2) == 1,
			Configuration: randomString(r, 50),
		},
		&PauseResult{},
		&ResumeResult{
			StrategyName: randomString(r, 30),
			IsDefault:    r.Intn(2) == 1,
		},
		&ErrorResult{
			Reason: randomString(r, 50),
		},
	}
}

func TestProperty10_JSONOutputFormatValidity(t *testing.T) {
	t.Parallel()

	const iterations = 100

	for i := range iterations {
		r := rand.New(rand.NewSource(int64(i)))
		results := generateRandomResults(r)

		for _, result := range results {
			jsonOutput := result.ToJSON()

			// 1. Output is valid JSON (json.Unmarshal succeeds)
			var parsed map[string]any
			err := json.Unmarshal([]byte(jsonOutput), &parsed)
			require.NoError(t, err, "iteration %d: ToJSON() produced invalid JSON for %T: %s", i, result, jsonOutput)

			// 2. Contains a "status" field
			statusVal, hasStatus := parsed["status"]
			require.True(t, hasStatus, "iteration %d: JSON output missing 'status' field for %T: %s", i, result, jsonOutput)

			// 3. Status is either "success" or "error"
			statusStr, ok := statusVal.(string)
			require.True(t, ok, "iteration %d: 'status' field is not a string for %T: %v", i, result, statusVal)
			assert.Contains(t, []string{"success", "error"}, statusStr,
				"iteration %d: status must be 'success' or 'error', got %q for %T", i, statusStr, result)

			// 4. Success results have status "success", ErrorResult has status "error"
			switch result.(type) {
			case *ErrorResult:
				assert.Equal(t, "error", statusStr,
					"iteration %d: ErrorResult should have status 'error'", i)
			default:
				assert.Equal(t, "success", statusStr,
					"iteration %d: %T should have status 'success'", i, result)
			}
		}
	}
}
