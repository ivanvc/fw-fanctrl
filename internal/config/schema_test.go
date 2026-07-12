package config

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateStrategyReferences_ValidConfig(t *testing.T) {
	t.Parallel()
	data := &ConfigData{
		DefaultStrategy:       "lazy",
		StrategyOnDischarging: "agile",
		Strategies: map[string]StrategyDef{
			"lazy":  {SpeedCurve: []SpeedPoint{{Temp: 0, Speed: 0}}},
			"agile": {SpeedCurve: []SpeedPoint{{Temp: 0, Speed: 50}}},
		},
	}
	err := ValidateStrategyReferences(data)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestValidateStrategyReferences_EmptyDischarging(t *testing.T) {
	t.Parallel()
	data := &ConfigData{
		DefaultStrategy:       "lazy",
		StrategyOnDischarging: "",
		Strategies: map[string]StrategyDef{
			"lazy": {SpeedCurve: []SpeedPoint{{Temp: 0, Speed: 0}}},
		},
	}
	err := ValidateStrategyReferences(data)
	if err != nil {
		t.Fatalf("expected no error for empty strategyOnDischarging, got: %v", err)
	}
}

func TestValidateStrategyReferences_InvalidDefaultStrategy(t *testing.T) {
	t.Parallel()
	data := &ConfigData{
		DefaultStrategy:       "nonexistent",
		StrategyOnDischarging: "",
		Strategies: map[string]StrategyDef{
			"lazy": {SpeedCurve: []SpeedPoint{{Temp: 0, Speed: 0}}},
		},
	}
	err := ValidateStrategyReferences(data)
	if err == nil {
		t.Fatal("expected error for nonexistent default strategy")
	}
	if !strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("error should mention strategy name, got: %v", err)
	}
	if !strings.Contains(err.Error(), "lazy") {
		t.Errorf("error should list available strategies, got: %v", err)
	}
}

func TestValidateStrategyReferences_InvalidDischargingStrategy(t *testing.T) {
	t.Parallel()
	data := &ConfigData{
		DefaultStrategy:       "lazy",
		StrategyOnDischarging: "missing",
		Strategies: map[string]StrategyDef{
			"lazy": {SpeedCurve: []SpeedPoint{{Temp: 0, Speed: 0}}},
		},
	}
	err := ValidateStrategyReferences(data)
	if err == nil {
		t.Fatal("expected error for nonexistent discharging strategy")
	}
	if !strings.Contains(err.Error(), "missing") {
		t.Errorf("error should mention strategy name, got: %v", err)
	}
}

func TestValidateStrategyReferences_NoStrategies(t *testing.T) {
	t.Parallel()
	data := &ConfigData{
		DefaultStrategy:       "lazy",
		StrategyOnDischarging: "",
		Strategies:            map[string]StrategyDef{},
	}
	err := ValidateStrategyReferences(data)
	if err == nil {
		t.Fatal("expected error for empty strategies map")
	}
	if !strings.Contains(err.Error(), "at least one strategy") {
		t.Errorf("error should mention 'at least one strategy', got: %v", err)
	}
}

func TestValidateSchema_RejectsInvalidSpeed(t *testing.T) {
	t.Parallel()
	invalid := []byte(`{
		"$schema": "./config.schema.json",
		"defaultStrategy": "lazy",
		"strategyOnDischarging": "",
		"strategies": {
			"lazy": {"speedCurve": [{"temp": 0, "speed": 200}]}
		}
	}`)
	err := ValidateSchema(invalid)
	if err == nil {
		t.Fatal("expected error for speed 200 (exceeds max 100)")
	}
	t.Log("Got expected error:", err)
}

func TestValidateSchema_RejectsAdditionalProperties(t *testing.T) {
	t.Parallel()
	invalid := []byte(`{
		"$schema": "./config.schema.json",
		"defaultStrategy": "lazy",
		"strategyOnDischarging": "",
		"strategies": {
			"lazy": {"speedCurve": [{"temp": 0, "speed": 50}]}
		},
		"extraField": true
	}`)
	err := ValidateSchema(invalid)
	if err == nil {
		t.Fatal("expected error for additional property")
	}
	t.Log("Got expected error:", err)
}

func TestValidateSchema_AcceptsValidConfig(t *testing.T) {
	t.Parallel()
	valid := []byte(`{
		"$schema": "./config.schema.json",
		"defaultStrategy": "lazy",
		"strategyOnDischarging": "",
		"strategies": {
			"lazy": {"speedCurve": [{"temp": 0, "speed": 50}]}
		}
	}`)
	err := ValidateSchema(valid)
	if err != nil {
		t.Fatalf("expected valid config to pass, got: %v", err)
	}
}

func TestValidateSchema_RejectsMissingRequiredField(t *testing.T) {
	t.Parallel()
	// Missing "strategies" field
	invalid := []byte(`{
		"$schema": "./config.schema.json",
		"defaultStrategy": "lazy",
		"strategyOnDischarging": ""
	}`)
	err := ValidateSchema(invalid)
	if err == nil {
		t.Fatal("expected error for missing required field 'strategies'")
	}
	if !strings.Contains(err.Error(), "strategies") {
		t.Errorf("error should mention 'strategies', got: %v", err)
	}
	t.Log("Got expected error:", err)
}

func TestValidateSchema_RejectsInvalidStrategyKey(t *testing.T) {
	t.Parallel()
	// Strategy key with spaces violates the pattern ^[a-zA-Z0-9_-]+$
	invalid := []byte(`{
		"$schema": "./config.schema.json",
		"defaultStrategy": "bad name",
		"strategyOnDischarging": "",
		"strategies": {
			"bad name": {"speedCurve": [{"temp": 0, "speed": 50}]}
		}
	}`)
	err := ValidateSchema(invalid)
	if err == nil {
		t.Fatal("expected error for invalid strategy key pattern")
	}
	t.Log("Got expected error:", err)
}

func TestValidateSchema_RejectsEmptySpeedCurve(t *testing.T) {
	t.Parallel()
	// speedCurve must have minItems: 1
	invalid := []byte(`{
		"$schema": "./config.schema.json",
		"defaultStrategy": "lazy",
		"strategyOnDischarging": "",
		"strategies": {
			"lazy": {"speedCurve": []}
		}
	}`)
	err := ValidateSchema(invalid)
	if err == nil {
		t.Fatal("expected error for empty speedCurve")
	}
	t.Log("Got expected error:", err)
}

// Feature: go-rewrite, Property 2: Configuration Rejection for Invalid References
// For any ConfigData where defaultStrategy or non-empty strategyOnDischarging references
// a missing key, validation returns an error.
// **Validates: Requirements 2.7, 2.8**
func TestProperty2_ConfigRejectionForInvalidReferences(t *testing.T) {
	t.Parallel()

	const iterations = 100
	// Valid strategy name characters for generating random names.
	const nameChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

	// randomName generates a random strategy name of length 1-15 from valid characters.
	randomName := func(rng *rand.Rand) string {
		length := rng.Intn(15) + 1
		b := make([]byte, length)
		for i := range b {
			b[i] = nameChars[rng.Intn(len(nameChars))]
		}
		return string(b)
	}

	// generateStrategies creates a map with 1-5 random strategies, each with a valid speed curve.
	generateStrategies := func(rng *rand.Rand) map[string]StrategyDef {
		count := rng.Intn(5) + 1
		strategies := make(map[string]StrategyDef, count)
		for i := 0; i < count; i++ {
			name := randomName(rng)
			strategies[name] = StrategyDef{
				SpeedCurve: []SpeedPoint{{Temp: 0, Speed: rng.Intn(101)}},
			}
		}
		return strategies
	}

	// generateMissingName generates a name guaranteed to NOT be in the given strategies map.
	generateMissingName := func(rng *rand.Rand, strategies map[string]StrategyDef) string {
		for {
			name := randomName(rng)
			if _, exists := strategies[name]; !exists {
				return name
			}
		}
	}

	rng := rand.New(rand.NewSource(42))

	t.Run("invalid_defaultStrategy", func(t *testing.T) {
		t.Parallel()
		localRng := rand.New(rand.NewSource(100))
		for i := 0; i < iterations; i++ {
			strategies := generateStrategies(localRng)
			missingDefault := generateMissingName(localRng, strategies)

			// Pick a valid discharging strategy (either empty or an existing key).
			var discharging string
			if localRng.Intn(2) == 0 {
				discharging = ""
			} else {
				// Pick an existing key for discharging.
				for k := range strategies {
					discharging = k
					break
				}
			}

			data := &ConfigData{
				DefaultStrategy:       missingDefault,
				StrategyOnDischarging: discharging,
				Strategies:            strategies,
			}

			err := ValidateStrategyReferences(data)
			assert.Error(t, err, "iteration %d: expected error when defaultStrategy=%q is missing from strategies %v",
				i, missingDefault, strategyKeys(strategies))
		}
	})

	t.Run("invalid_strategyOnDischarging", func(t *testing.T) {
		t.Parallel()
		localRng := rand.New(rand.NewSource(200))
		for i := 0; i < iterations; i++ {
			strategies := generateStrategies(localRng)

			// Pick a valid default strategy from the existing keys.
			var validDefault string
			for k := range strategies {
				validDefault = k
				break
			}

			missingDischarging := generateMissingName(localRng, strategies)

			data := &ConfigData{
				DefaultStrategy:       validDefault,
				StrategyOnDischarging: missingDischarging,
				Strategies:            strategies,
			}

			err := ValidateStrategyReferences(data)
			assert.Error(t, err, "iteration %d: expected error when strategyOnDischarging=%q is missing from strategies %v",
				i, missingDischarging, strategyKeys(strategies))
		}
	})

	t.Run("both_references_invalid", func(t *testing.T) {
		t.Parallel()
		localRng := rand.New(rand.NewSource(300))
		for i := 0; i < iterations; i++ {
			strategies := generateStrategies(localRng)
			missingDefault := generateMissingName(localRng, strategies)
			missingDischarging := generateMissingName(localRng, strategies)

			data := &ConfigData{
				DefaultStrategy:       missingDefault,
				StrategyOnDischarging: missingDischarging,
				Strategies:            strategies,
			}

			err := ValidateStrategyReferences(data)
			assert.Error(t, err, "iteration %d: expected error when both defaultStrategy=%q and strategyOnDischarging=%q are missing from strategies %v",
				i, missingDefault, missingDischarging, strategyKeys(strategies))
		}
	})

	// Use the shared rng for a mixed scenario test.
	t.Run("mixed_random_invalid_references", func(t *testing.T) {
		t.Parallel()
		localRng := rand.New(rand.NewSource(rng.Int63()))
		for i := 0; i < iterations; i++ {
			strategies := generateStrategies(localRng)

			// Randomly decide which reference(s) to make invalid.
			// 0 = invalid default only, 1 = invalid discharging only, 2 = both invalid
			scenario := localRng.Intn(3)

			var defaultStrategy, discharging string

			switch scenario {
			case 0:
				// Invalid default, valid (or empty) discharging.
				defaultStrategy = generateMissingName(localRng, strategies)
				if localRng.Intn(2) == 0 {
					discharging = ""
				} else {
					for k := range strategies {
						discharging = k
						break
					}
				}
			case 1:
				// Valid default, invalid non-empty discharging.
				for k := range strategies {
					defaultStrategy = k
					break
				}
				discharging = generateMissingName(localRng, strategies)
			case 2:
				// Both invalid.
				defaultStrategy = generateMissingName(localRng, strategies)
				discharging = generateMissingName(localRng, strategies)
			}

			data := &ConfigData{
				DefaultStrategy:       defaultStrategy,
				StrategyOnDischarging: discharging,
				Strategies:            strategies,
			}

			err := ValidateStrategyReferences(data)
			assert.Error(t, err, "iteration %d (scenario %d): expected error for invalid reference(s) in strategies %v",
				i, scenario, strategyKeys(strategies))
		}
	})
}

// strategyKeys returns the keys of a strategy map for diagnostic output.
func strategyKeys(strategies map[string]StrategyDef) []string {
	keys := make([]string, 0, len(strategies))
	for k := range strategies {
		keys = append(keys, fmt.Sprintf("%q", k))
	}
	return keys
}
