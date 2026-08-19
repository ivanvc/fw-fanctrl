package controller

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/ivanvc/fw-fanctrl/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStrategy_AppliesDefaults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		def          config.StrategyDef
		wantFreq     int
		wantInterval int
	}{
		{
			name:         "zero values get defaults",
			def:          config.StrategyDef{SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			wantFreq:     5,
			wantInterval: 20,
		},
		{
			name:         "explicit values preserved",
			def:          config.StrategyDef{FanSpeedUpdateFrequency: 10, MovingAverageInterval: 30, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			wantFreq:     10,
			wantInterval: 30,
		},
		{
			name:         "only frequency zero gets default",
			def:          config.StrategyDef{FanSpeedUpdateFrequency: 0, MovingAverageInterval: 15, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			wantFreq:     5,
			wantInterval: 15,
		},
		{
			name:         "only interval zero gets default",
			def:          config.StrategyDef{FanSpeedUpdateFrequency: 3, MovingAverageInterval: 0, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			wantFreq:     3,
			wantInterval: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := NewStrategy("test", tt.def)
			require.NotNil(t, s)
			assert.Equal(t, "test", s.Name)
			assert.Equal(t, tt.wantFreq, s.FanSpeedUpdateFrequency)
			assert.Equal(t, tt.wantInterval, s.MovingAverageInterval)
			assert.Equal(t, tt.def.SpeedCurve, s.SpeedCurve)
		})
	}
}

func TestResolveStrategy_OverrideSupersedes(t *testing.T) {
	t.Parallel()

	cfg := &config.Configuration{
		Data: &config.ConfigData{
			DefaultStrategy:       "default",
			StrategyOnDischarging: "battery",
			Strategies: map[string]config.StrategyDef{
				"default": {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
				"battery": {FanSpeedUpdateFrequency: 3, SpeedCurve: []config.SpeedPoint{{Temp: 40, Speed: 20}}},
			},
		},
	}

	override := &Strategy{
		Name:                    "custom",
		FanSpeedUpdateFrequency: 7,
		MovingAverageInterval:   25,
		SpeedCurve:              []config.SpeedPoint{{Temp: 60, Speed: 50}},
	}

	// Override should be returned regardless of power state.
	result := ResolveStrategy(cfg, override, true)
	assert.Equal(t, override, result)

	result = ResolveStrategy(cfg, override, false)
	assert.Equal(t, override, result)
}

func TestResolveStrategy_OnACUsesDefault(t *testing.T) {
	t.Parallel()

	cfg := &config.Configuration{
		Data: &config.ConfigData{
			DefaultStrategy:       "default",
			StrategyOnDischarging: "battery",
			Strategies: map[string]config.StrategyDef{
				"default": {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
				"battery": {FanSpeedUpdateFrequency: 3, SpeedCurve: []config.SpeedPoint{{Temp: 40, Speed: 20}}},
			},
		},
	}

	result := ResolveStrategy(cfg, nil, true)
	assert.Equal(t, "default", result.Name)
	assert.Equal(t, 5, result.FanSpeedUpdateFrequency)
}

func TestResolveStrategy_OnBatteryWithDischargingStrategy(t *testing.T) {
	t.Parallel()

	cfg := &config.Configuration{
		Data: &config.ConfigData{
			DefaultStrategy:       "default",
			StrategyOnDischarging: "battery",
			Strategies: map[string]config.StrategyDef{
				"default": {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
				"battery": {FanSpeedUpdateFrequency: 3, SpeedCurve: []config.SpeedPoint{{Temp: 40, Speed: 20}}},
			},
		},
	}

	result := ResolveStrategy(cfg, nil, false)
	assert.Equal(t, "battery", result.Name)
	assert.Equal(t, 3, result.FanSpeedUpdateFrequency)
}

func TestResolveStrategy_OnBatteryEmptyDischargingUsesDefault(t *testing.T) {
	t.Parallel()

	cfg := &config.Configuration{
		Data: &config.ConfigData{
			DefaultStrategy:       "default",
			StrategyOnDischarging: "",
			Strategies: map[string]config.StrategyDef{
				"default": {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			},
		},
	}

	result := ResolveStrategy(cfg, nil, false)
	assert.Equal(t, "default", result.Name)
}

// Feature: go-rewrite, Property 3: Strategy Resolution Without Override
// For any valid config and power state, with no override: on AC or empty
// strategyOnDischarging → defaultStrategy; on battery with non-empty
// strategyOnDischarging → strategyOnDischarging.
// **Validates: Requirements 3.1, 3.2, 3.3**
func TestProperty3_StrategyResolutionWithoutOverride(t *testing.T) {
	t.Parallel()

	const iterations = 200

	for i := range iterations {
		t.Run(fmt.Sprintf("iteration_%d", i), func(t *testing.T) {
			t.Parallel()

			// Each subtest runs in its own goroutine (t.Parallel above), so it needs
			// its own *rand.Rand: math/rand.Rand is not safe for concurrent use.
			rng := rand.New(rand.NewSource(int64(42 + i)))

			// Generate a random number of strategies (1 to 5).
			numStrategies := rng.Intn(5) + 1
			strategies := make(map[string]config.StrategyDef, numStrategies)
			strategyNames := make([]string, 0, numStrategies)

			for j := range numStrategies {
				name := fmt.Sprintf("strategy_%d_%d", i, j)
				strategyNames = append(strategyNames, name)
				strategies[name] = config.StrategyDef{
					FanSpeedUpdateFrequency: rng.Intn(20) + 1,
					MovingAverageInterval:   rng.Intn(50) + 1,
					SpeedCurve:              []config.SpeedPoint{{Temp: float64(rng.Intn(80) + 20), Speed: rng.Intn(100)}},
				}
			}

			// Pick a random defaultStrategy from the available strategies.
			defaultStrategy := strategyNames[rng.Intn(len(strategyNames))]

			// Randomly decide if strategyOnDischarging is empty or references a valid strategy.
			var strategyOnDischarging string
			if rng.Intn(2) == 1 {
				strategyOnDischarging = strategyNames[rng.Intn(len(strategyNames))]
			}

			cfg := &config.Configuration{
				Data: &config.ConfigData{
					DefaultStrategy:       defaultStrategy,
					StrategyOnDischarging: strategyOnDischarging,
					Strategies:            strategies,
				},
			}

			// Test with random power state.
			onAC := rng.Intn(2) == 1

			result := ResolveStrategy(cfg, nil, onAC)
			require.NotNil(t, result)

			if onAC || strategyOnDischarging == "" {
				// On AC or empty strategyOnDischarging: should use defaultStrategy.
				assert.Equal(t, defaultStrategy, result.Name,
					"on AC=%v with strategyOnDischarging=%q, expected defaultStrategy=%q but got %q",
					onAC, strategyOnDischarging, defaultStrategy, result.Name)
			} else {
				// On battery with non-empty strategyOnDischarging: should use strategyOnDischarging.
				assert.Equal(t, strategyOnDischarging, result.Name,
					"on battery with strategyOnDischarging=%q, expected that but got %q",
					strategyOnDischarging, result.Name)
			}
		})
	}
}

// Feature: go-rewrite, Property 4: Strategy Override Supersedes Power State
// For any valid config, power state, and valid override, resolved strategy always equals the override.
// **Validates: Requirements 3.4**
func TestProperty4_StrategyOverrideSupersedes(t *testing.T) {
	t.Parallel()

	const iterations = 200

	for i := range iterations {
		t.Run(fmt.Sprintf("iteration_%d", i), func(t *testing.T) {
			t.Parallel()

			// Each subtest runs in its own goroutine (t.Parallel above), so it needs
			// its own *rand.Rand: math/rand.Rand is not safe for concurrent use.
			rng := rand.New(rand.NewSource(int64(99 + i)))

			// Generate a random number of strategies (1 to 5).
			numStrategies := rng.Intn(5) + 1
			strategies := make(map[string]config.StrategyDef, numStrategies)
			strategyNames := make([]string, 0, numStrategies)

			for j := range numStrategies {
				name := fmt.Sprintf("strat_%d_%d", i, j)
				strategyNames = append(strategyNames, name)
				strategies[name] = config.StrategyDef{
					FanSpeedUpdateFrequency: rng.Intn(20) + 1,
					MovingAverageInterval:   rng.Intn(50) + 1,
					SpeedCurve:              []config.SpeedPoint{{Temp: float64(rng.Intn(80) + 20), Speed: rng.Intn(100)}},
				}
			}

			// Pick a random defaultStrategy from the available strategies.
			defaultStrategy := strategyNames[rng.Intn(len(strategyNames))]

			// Randomly decide if strategyOnDischarging is empty or references a valid strategy.
			var strategyOnDischarging string
			if rng.Intn(2) == 1 {
				strategyOnDischarging = strategyNames[rng.Intn(len(strategyNames))]
			}

			cfg := &config.Configuration{
				Data: &config.ConfigData{
					DefaultStrategy:       defaultStrategy,
					StrategyOnDischarging: strategyOnDischarging,
					Strategies:            strategies,
				},
			}

			// Generate a random override strategy.
			overrideName := fmt.Sprintf("override_%d", i)
			numPoints := rng.Intn(5) + 1
			curve := make([]config.SpeedPoint, numPoints)
			for p := range numPoints {
				curve[p] = config.SpeedPoint{
					Temp:  float64(rng.Intn(100)),
					Speed: rng.Intn(101),
				}
			}
			override := &Strategy{
				Name:                    overrideName,
				FanSpeedUpdateFrequency: rng.Intn(20) + 1,
				MovingAverageInterval:   rng.Intn(100) + 1,
				SpeedCurve:              curve,
			}

			// Test both power states: on AC and on battery.
			resultOnAC := ResolveStrategy(cfg, override, true)
			assert.Equal(t, override, resultOnAC,
				"with override=%q on AC, expected override to be returned", overrideName)

			resultOnBattery := ResolveStrategy(cfg, override, false)
			assert.Equal(t, override, resultOnBattery,
				"with override=%q on battery, expected override to be returned", overrideName)
		})
	}
}
