package controller

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ivanvc/fw-fanctrl/internal/config"
	"github.com/ivanvc/fw-fanctrl/internal/hardware"
	"github.com/ivanvc/fw-fanctrl/internal/output"
	"github.com/ivanvc/fw-fanctrl/internal/tempbuffer"
)

// FanController manages the fan control loop, reading temperature and adjusting
// fan speed according to the active strategy.
type FanController struct {
	hw           hardware.HardwareController
	config       *config.Configuration
	override     *Strategy // nil when no override active
	outputFormat output.Format
	speed        int
	tempHistory  *tempbuffer.Buffer
	active       bool // whether the controller is actively controlling (opposite of paused)
	timecount    int
	mu           sync.Mutex // protects state accessed by socket handler

	// Most recent computed values (protected by mu).
	currentTemp   float64
	movingAvgTemp float64
	effectiveTemp float64
}

// New creates a new FanController with the given hardware controller, configuration,
// and output format. The controller starts in the active (non-paused) state.
func New(hw hardware.HardwareController, cfg *config.Configuration, outputFormat output.Format) *FanController {
	return &FanController{
		hw:           hw,
		config:       cfg,
		outputFormat: outputFormat,
		active:       true,
		tempHistory:  tempbuffer.New(),
	}
}

// Run starts the fan control loop, ticking every 1 second. It reads temperature,
// maintains history, and periodically computes and applies fan speed based on the
// active strategy. When paused, it sleeps 5 seconds and skips the loop body.
// Run returns nil when the context is cancelled.
func (fc *FanController) Run(ctx context.Context, silent bool) error {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := fc.tick(ctx, silent); err != nil {
				return err
			}
		}
	}
}

// tick executes a single iteration of the control loop.
func (fc *FanController) tick(ctx context.Context, silent bool) error {
	fc.mu.Lock()
	active := fc.active
	fc.mu.Unlock()

	if !active {
		// When paused, sleep 5 seconds (but respect context cancellation).
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
		return nil
	}

	// Read temperature (no lock held during hardware call).
	temp, _ := fc.hw.GetTemperature()

	fc.mu.Lock()
	fc.currentTemp = temp
	fc.tempHistory.Append(temp)
	timecount := fc.timecount
	override := fc.override
	fc.mu.Unlock()

	// Determine the update frequency from the current strategy.
	onAC, _ := fc.hw.IsOnAC()

	fc.mu.Lock()
	strategy := ResolveStrategy(fc.config, override, onAC)
	updateFreq := strategy.FanSpeedUpdateFrequency
	fc.mu.Unlock()

	if timecount%updateFreq == 0 {
		fc.mu.Lock()
		// Compute moving average from history.
		fc.movingAvgTemp = fc.tempHistory.MovingAverage(strategy.MovingAverageInterval)

		// Compute effective temperature.
		fc.effectiveTemp = computeEffectiveTemp(temp, fc.movingAvgTemp)

		// Interpolate speed from the strategy's speed curve.
		newSpeed := interpolateSpeed(strategy.SpeedCurve, fc.effectiveTemp)
		fc.speed = newSpeed
		fc.mu.Unlock()

		// Apply speed via hardware (outside lock).
		_ = fc.hw.SetSpeed(newSpeed)
	}

	// Print status if not silent.
	if !silent {
		fc.printStatus()
	}

	fc.mu.Lock()
	fc.timecount++
	fc.mu.Unlock()

	return nil
}

// printStatus outputs the current status using the configured output format.
func (fc *FanController) printStatus() {
	fc.mu.Lock()
	onAC, _ := fc.hw.IsOnAC()
	strategy := ResolveStrategy(fc.config, fc.override, onAC)
	result := &output.StatusResult{
		StrategyName:        strategy.Name,
		IsDefault:           fc.override == nil,
		Speed:               fc.speed,
		Temperature:         fc.currentTemp,
		MovingAvgTemp:       fc.movingAvgTemp,
		EffectiveTemp:       fc.effectiveTemp,
		Active:              fc.active,
		DefaultStrategy:     fc.config.Data.DefaultStrategy,
		DischargingStrategy: fc.config.Data.StrategyOnDischarging,
	}
	fc.mu.Unlock()

	fmt.Println(output.FormatResult(result, fc.outputFormat))
}

// interpolateSpeed returns the fan speed for the given effective temperature
// by performing linear interpolation on the speed curve.
// If effectiveTemp is at or below the lowest curve point, returns that point's speed.
// If effectiveTemp is at or above the highest curve point, returns that point's speed.
// Otherwise, linearly interpolates between the two bracketing points and truncates to int.
func interpolateSpeed(curve []config.SpeedPoint, effectiveTemp float64) int {
	if len(curve) == 0 {
		return 0
	}

	// Clamp below lowest point.
	if effectiveTemp <= curve[0].Temp {
		return curve[0].Speed
	}

	// Clamp above highest point.
	last := len(curve) - 1
	if effectiveTemp >= curve[last].Temp {
		return curve[last].Speed
	}

	// Find bracketing points and interpolate.
	for i := 1; i < len(curve); i++ {
		if effectiveTemp <= curve[i].Temp {
			lo := curve[i-1]
			hi := curve[i]
			ratio := (effectiveTemp - lo.Temp) / (hi.Temp - lo.Temp)
			speed := float64(lo.Speed) + ratio*float64(hi.Speed-lo.Speed)
			return int(speed)
		}
	}

	// Should not reach here given the guards above, but return last speed as safety.
	return curve[last].Speed
}

// computeEffectiveTemp returns the effective temperature used for fan speed
// calculation: the minimum of the moving average and the current instantaneous
// temperature.
func computeEffectiveTemp(currentTemp float64, movingAvg float64) float64 {
	if currentTemp < movingAvg {
		return currentTemp
	}
	return movingAvg
}

// HandleCommand dispatches a runtime command and returns the appropriate result.
// It is safe for concurrent use (called from the socket server goroutine).
func (fc *FanController) HandleCommand(command string, args []string) output.Result {
	switch command {
	case "use":
		return fc.handleUse(args)
	case "reset":
		return fc.handleReset()
	case "reload":
		return fc.handleReload()
	case "pause":
		return fc.handlePause()
	case "resume":
		return fc.handleResume()
	case "print":
		return fc.handlePrint(args)
	case "set_config":
		return fc.handleSetConfig(args)
	default:
		return &output.ErrorResult{Reason: fmt.Sprintf("unknown command: %s", command)}
	}
}

// handleUse validates the strategy exists, sets it as override, and resets timecount.
func (fc *FanController) handleUse(args []string) output.Result {
	if len(args) == 0 {
		return &output.ErrorResult{Reason: "use command requires a strategy name"}
	}
	name := args[0]

	fc.mu.Lock()
	defer fc.mu.Unlock()

	_, exists := fc.config.Data.Strategies[name]
	if !exists {
		return &output.ErrorResult{Reason: fmt.Sprintf("strategy '%s' not found in configuration", name)}
	}

	def := fc.config.Data.Strategies[name]
	fc.override = NewStrategy(name, def)
	fc.timecount = 0

	return &output.StrategyChangeResult{StrategyName: name, IsDefault: false}
}

// handleReset clears the strategy override and resets timecount.
func (fc *FanController) handleReset() output.Result {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	fc.override = nil
	fc.timecount = 0

	// Resolve the current strategy based on power state.
	onAC, _ := fc.hw.IsOnAC()
	resolved := ResolveStrategy(fc.config, nil, onAC)

	return &output.StrategyResetResult{StrategyName: resolved.Name, IsDefault: true}
}

// handleReload re-reads the configuration file and re-resolves the override if active.
func (fc *FanController) handleReload() output.Result {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	if err := fc.config.Reload(); err != nil {
		return &output.ErrorResult{Reason: fmt.Sprintf("reload failed: %s", err.Error())}
	}

	// Re-resolve override if active.
	if fc.override != nil {
		if _, exists := fc.config.Data.Strategies[fc.override.Name]; exists {
			def := fc.config.Data.Strategies[fc.override.Name]
			fc.override = NewStrategy(fc.override.Name, def)
		} else {
			fc.override = nil
		}
	}

	onAC, _ := fc.hw.IsOnAC()
	resolved := ResolveStrategy(fc.config, fc.override, onAC)

	return &output.ReloadResult{StrategyName: resolved.Name, IsDefault: fc.override == nil}
}

// handlePause restores automatic fan control and sets the paused state.
func (fc *FanController) handlePause() output.Result {
	// Call hardware outside the lock for brevity, but acceptable to hold briefly.
	_ = fc.hw.RestoreAutoFan()

	fc.mu.Lock()
	fc.active = false
	fc.mu.Unlock()

	return &output.PauseResult{}
}

// handleResume clears the paused state.
func (fc *FanController) handleResume() output.Result {
	fc.mu.Lock()
	fc.active = true

	onAC, _ := fc.hw.IsOnAC()
	resolved := ResolveStrategy(fc.config, fc.override, onAC)
	isDefault := fc.override == nil
	fc.mu.Unlock()

	return &output.ResumeResult{StrategyName: resolved.Name, IsDefault: isDefault}
}

// handlePrint returns information based on the print selection.
func (fc *FanController) handlePrint(args []string) output.Result {
	selection := "all"
	if len(args) > 0 && args[0] != "" {
		selection = args[0]
	}

	fc.mu.Lock()
	defer fc.mu.Unlock()

	onAC, _ := fc.hw.IsOnAC()
	resolved := ResolveStrategy(fc.config, fc.override, onAC)
	isDefault := fc.override == nil

	switch selection {
	case "all", "status":
		return &output.StatusResult{
			StrategyName:        resolved.Name,
			IsDefault:           isDefault,
			Speed:               fc.speed,
			Temperature:         fc.currentTemp,
			MovingAvgTemp:       fc.movingAvgTemp,
			EffectiveTemp:       fc.effectiveTemp,
			Active:              fc.active,
			DefaultStrategy:     fc.config.Data.DefaultStrategy,
			DischargingStrategy: fc.config.Data.StrategyOnDischarging,
		}
	case "active":
		return &output.PrintActiveResult{Active: fc.active}
	case "current":
		return &output.PrintCurrentResult{StrategyName: resolved.Name, IsDefault: isDefault}
	case "list":
		return &output.PrintListResult{Strategies: fc.config.StrategyNames()}
	case "speed":
		return &output.PrintSpeedResult{Speed: fc.speed}
	default:
		return &output.ErrorResult{Reason: fmt.Sprintf("unknown print selection: '%s'. Valid: all, status, active, current, list, speed", selection)}
	}
}

// handleSetConfig replaces the configuration with the provided JSON and re-resolves the override.
func (fc *FanController) handleSetConfig(args []string) output.Result {
	if len(args) == 0 {
		return &output.ErrorResult{Reason: "set_config command requires a JSON configuration string"}
	}
	rawJSON := strings.Join(args, " ")

	fc.mu.Lock()
	defer fc.mu.Unlock()

	if err := fc.config.Replace(rawJSON); err != nil {
		return &output.ErrorResult{Reason: fmt.Sprintf("set_config failed: %s", err.Error())}
	}

	// Persist to disk (best-effort; in-memory config is already updated).
	if err := fc.config.Save(); err != nil {
		// Still apply in memory, but report persistence failure.
		onAC, _ := fc.hw.IsOnAC()
		resolved := ResolveStrategy(fc.config, fc.override, onAC)
		return &output.ErrorResult{Reason: fmt.Sprintf("configuration applied in memory but failed to persist: %s. Strategy in use: '%s'", err.Error(), resolved.Name)}
	}

	// Re-resolve override if active.
	if fc.override != nil {
		if _, exists := fc.config.Data.Strategies[fc.override.Name]; exists {
			def := fc.config.Data.Strategies[fc.override.Name]
			fc.override = NewStrategy(fc.override.Name, def)
		} else {
			fc.override = nil
		}
	}

	onAC, _ := fc.hw.IsOnAC()
	resolved := ResolveStrategy(fc.config, fc.override, onAC)

	return &output.SetConfigResult{
		StrategyName:  resolved.Name,
		IsDefault:     fc.override == nil,
		Configuration: rawJSON,
	}
}
