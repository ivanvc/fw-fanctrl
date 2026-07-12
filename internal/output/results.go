package output

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Result is the interface that all command results implement.
// It provides formatting in both NATURAL (human-readable) and JSON formats.
type Result interface {
	ToNatural() string
	ToJSON() string
}

// FormatResult formats a Result according to the given Format.
// NATURAL format always ends with a newline for clean terminal output.
func FormatResult(r Result, f Format) string {
	var s string
	if f == FormatJSON {
		s = r.ToJSON()
	} else {
		s = r.ToNatural()
	}
	if len(s) > 0 && s[len(s)-1] != '\n' {
		s += "\n"
	}
	return s
}

// StrategyChangeResult is returned when the active strategy is changed via "use".
type StrategyChangeResult struct {
	StrategyName string
	IsDefault    bool
}

func (r *StrategyChangeResult) ToNatural() string {
	return fmt.Sprintf("Strategy in use: '%s'\nDefault: %t", r.StrategyName, r.IsDefault)
}

func (r *StrategyChangeResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status":   "success",
		"strategy": r.StrategyName,
		"default":  r.IsDefault,
	})
}

// StrategyResetResult is returned when the strategy override is cleared via "reset".
type StrategyResetResult struct {
	StrategyName string
	IsDefault    bool
}

func (r *StrategyResetResult) ToNatural() string {
	return fmt.Sprintf("Strategy reset to default! Strategy in use: '%s'\nDefault: %t", r.StrategyName, r.IsDefault)
}

func (r *StrategyResetResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status":   "success",
		"strategy": r.StrategyName,
		"default":  r.IsDefault,
	})
}

// StatusResult is returned for "print all" or the daemon's per-second status output.
type StatusResult struct {
	StrategyName        string
	IsDefault           bool
	Speed               int
	Temperature         float64
	MovingAvgTemp       float64
	EffectiveTemp       float64
	Active              bool
	DefaultStrategy     string
	DischargingStrategy string
}

func (r *StatusResult) ToNatural() string {
	return fmt.Sprintf(
		"Strategy: '%s'\nDefault: %t\nSpeed: %d%%\nTemp: %.0f°C\nMovingAverageTemp: %.0f°C\nEffectiveTemp: %.0f°C\nActive: %t\nDefaultStrategy: '%s'\nDischargingStrategy: '%s'",
		r.StrategyName,
		r.IsDefault,
		r.Speed,
		r.Temperature,
		r.MovingAvgTemp,
		r.EffectiveTemp,
		r.Active,
		r.DefaultStrategy,
		r.DischargingStrategy,
	)
}

func (r *StatusResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status":                   "success",
		"strategy":                 r.StrategyName,
		"default":                  r.IsDefault,
		"speed":                    r.Speed,
		"temperature":              r.Temperature,
		"movingAverageTemperature": r.MovingAvgTemp,
		"effectiveTemperature":     r.EffectiveTemp,
		"active":                   r.Active,
		"defaultStrategy":          r.DefaultStrategy,
		"dischargingStrategy":      r.DischargingStrategy,
	})
}

// PrintActiveResult is returned for "print active".
type PrintActiveResult struct {
	Active bool
}

func (r *PrintActiveResult) ToNatural() string {
	return fmt.Sprintf("Active: %t", r.Active)
}

func (r *PrintActiveResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status": "success",
		"active": r.Active,
	})
}

// PrintCurrentResult is returned for "print current".
type PrintCurrentResult struct {
	StrategyName string
	IsDefault    bool
}

func (r *PrintCurrentResult) ToNatural() string {
	return fmt.Sprintf("Strategy in use: '%s'\nDefault: %t", r.StrategyName, r.IsDefault)
}

func (r *PrintCurrentResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status":   "success",
		"strategy": r.StrategyName,
		"default":  r.IsDefault,
	})
}

// PrintListResult is returned for "print list".
type PrintListResult struct {
	Strategies []string
}

func (r *PrintListResult) ToNatural() string {
	return "Strategy list: \n- " + strings.Join(r.Strategies, "\n- ")
}

func (r *PrintListResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status":     "success",
		"strategies": r.Strategies,
	})
}

// PrintSpeedResult is returned for "print speed".
type PrintSpeedResult struct {
	Speed int
}

func (r *PrintSpeedResult) ToNatural() string {
	return fmt.Sprintf("Current fan speed: '%d%%'", r.Speed)
}

func (r *PrintSpeedResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status": "success",
		"speed":  r.Speed,
	})
}

// ReloadResult is returned after a successful configuration reload.
type ReloadResult struct {
	StrategyName string
	IsDefault    bool
}

func (r *ReloadResult) ToNatural() string {
	return fmt.Sprintf("Reloaded with success! Strategy in use: '%s'\nDefault: %t", r.StrategyName, r.IsDefault)
}

func (r *ReloadResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status":   "success",
		"strategy": r.StrategyName,
		"default":  r.IsDefault,
	})
}

// SetConfigResult is returned after a successful configuration replacement.
type SetConfigResult struct {
	StrategyName  string
	IsDefault     bool
	Configuration string
}

func (r *SetConfigResult) ToNatural() string {
	return fmt.Sprintf("Configuration updated with success: %s.\nStrategy in use: %s\nDefault: %t", r.Configuration, r.StrategyName, r.IsDefault)
}

func (r *SetConfigResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status":        "success",
		"strategy":      r.StrategyName,
		"default":       r.IsDefault,
		"configuration": r.Configuration,
	})
}

// PauseResult is returned when the daemon is paused.
type PauseResult struct{}

func (r *PauseResult) ToNatural() string {
	return "Service paused! The hardware fan control will take over"
}

func (r *PauseResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status": "success",
	})
}

// ResumeResult is returned when the daemon is resumed.
type ResumeResult struct {
	StrategyName string
	IsDefault    bool
}

func (r *ResumeResult) ToNatural() string {
	return fmt.Sprintf("Service resumed!\nStrategy in use: '%s'\nDefault: %t", r.StrategyName, r.IsDefault)
}

func (r *ResumeResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status":   "success",
		"strategy": r.StrategyName,
		"default":  r.IsDefault,
	})
}

// ErrorResult is returned when a command fails.
type ErrorResult struct {
	Reason string
}

func (r *ErrorResult) ToNatural() string {
	return fmt.Sprintf("[Error] > %s", r.Reason)
}

func (r *ErrorResult) ToJSON() string {
	return mustJSON(map[string]any{
		"status": "error",
		"reason": r.Reason,
	})
}

// mustJSON marshals the given value to a single-line JSON string.
// It panics if marshaling fails, which should not happen for known map types.
func mustJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("output: failed to marshal JSON: %v", err))
	}
	return string(data)
}
