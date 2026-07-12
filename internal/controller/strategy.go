package controller

import "github.com/ivanvc/fw-fanctrl/internal/config"

// Strategy represents a resolved fan control strategy with runtime defaults applied.
type Strategy struct {
	Name                    string
	FanSpeedUpdateFrequency int
	MovingAverageInterval   int
	SpeedCurve              []config.SpeedPoint
}

// NewStrategy creates a Strategy from a name and a config.StrategyDef, applying
// default values for FanSpeedUpdateFrequency (5) and MovingAverageInterval (20)
// when the definition has zero values.
func NewStrategy(name string, def config.StrategyDef) *Strategy {
	freq := def.FanSpeedUpdateFrequency
	if freq == 0 {
		freq = 5
	}

	interval := def.MovingAverageInterval
	if interval == 0 {
		interval = 20
	}

	return &Strategy{
		Name:                    name,
		FanSpeedUpdateFrequency: freq,
		MovingAverageInterval:   interval,
		SpeedCurve:              def.SpeedCurve,
	}
}

// ResolveStrategy determines the active strategy based on the configuration,
// an optional override, and the current power state.
//
// Resolution rules:
//   - If override is non-nil, return override (regardless of power state).
//   - If on AC or strategyOnDischarging is empty: use defaultStrategy.
//   - If on battery and strategyOnDischarging is non-empty: use strategyOnDischarging.
func ResolveStrategy(cfg *config.Configuration, override *Strategy, onAC bool) *Strategy {
	if override != nil {
		return override
	}

	name := cfg.Data.DefaultStrategy
	if !onAC && cfg.Data.StrategyOnDischarging != "" {
		name = cfg.Data.StrategyOnDischarging
	}

	def := cfg.Data.Strategies[name]
	return NewStrategy(name, def)
}
