package controller

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanvc/fw-fanctrl/internal/config"
	"github.com/ivanvc/fw-fanctrl/internal/output"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockHW implements hardware.HardwareController for testing.
type mockHW struct {
	temperature float64
	onAC        bool
	speeds      []int // record of SetSpeed calls
	restored    bool
}

func (m *mockHW) GetTemperature() (float64, error) { return m.temperature, nil }
func (m *mockHW) SetSpeed(speed int) error         { m.speeds = append(m.speeds, speed); return nil }
func (m *mockHW) IsOnAC() (bool, error)            { return m.onAC, nil }
func (m *mockHW) RestoreAutoFan() error            { m.restored = true; return nil }

// newTestConfig creates a valid in-memory Configuration for testing.
func newTestConfig(t *testing.T) *config.Configuration {
	t.Helper()
	return &config.Configuration{
		Data: &config.ConfigData{
			DefaultStrategy:       "default",
			StrategyOnDischarging: "battery",
			Strategies: map[string]config.StrategyDef{
				"default":    {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
				"battery":    {FanSpeedUpdateFrequency: 3, SpeedCurve: []config.SpeedPoint{{Temp: 40, Speed: 20}}},
				"aggressive": {FanSpeedUpdateFrequency: 2, SpeedCurve: []config.SpeedPoint{{Temp: 30, Speed: 50}}},
			},
		},
	}
}

// newTestController creates a FanController with the mock hardware and test config.
func newTestController(t *testing.T) (*FanController, *mockHW) {
	t.Helper()
	hw := &mockHW{temperature: 50, onAC: true}
	cfg := newTestConfig(t)
	fc := New(hw, cfg, output.FormatNatural)
	return fc, hw
}

// --- use command tests ---

func TestHandleCommand_UseValidStrategy(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("use", []string{"aggressive"})

	scr, ok := result.(*output.StrategyChangeResult)
	require.True(t, ok, "expected StrategyChangeResult, got %T", result)
	assert.Equal(t, "aggressive", scr.StrategyName)
	assert.False(t, scr.IsDefault)

	// Verify override is set.
	fc.mu.Lock()
	require.NotNil(t, fc.override)
	assert.Equal(t, "aggressive", fc.override.Name)
	assert.Equal(t, 0, fc.timecount)
	fc.mu.Unlock()
}

func TestHandleCommand_UseInvalidStrategy(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("use", []string{"nonexistent"})

	errResult, ok := result.(*output.ErrorResult)
	require.True(t, ok, "expected ErrorResult, got %T", result)
	assert.Contains(t, errResult.Reason, "nonexistent")
	assert.Contains(t, errResult.Reason, "not found")
}

func TestHandleCommand_UseNoArgs(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("use", []string{})

	errResult, ok := result.(*output.ErrorResult)
	require.True(t, ok, "expected ErrorResult, got %T", result)
	assert.Contains(t, errResult.Reason, "requires a strategy name")
}

// --- reset command tests ---

func TestHandleCommand_ResetClearsOverride(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	// First set an override.
	fc.HandleCommand("use", []string{"aggressive"})

	// Then reset.
	result := fc.HandleCommand("reset", nil)

	rsr, ok := result.(*output.StrategyResetResult)
	require.True(t, ok, "expected StrategyResetResult, got %T", result)
	assert.Equal(t, "default", rsr.StrategyName)
	assert.True(t, rsr.IsDefault)

	// Verify override is cleared.
	fc.mu.Lock()
	assert.Nil(t, fc.override)
	assert.Equal(t, 0, fc.timecount)
	fc.mu.Unlock()
}

// --- pause command tests ---

func TestHandleCommand_Pause(t *testing.T) {
	t.Parallel()
	fc, hw := newTestController(t)

	result := fc.HandleCommand("pause", nil)

	_, ok := result.(*output.PauseResult)
	require.True(t, ok, "expected PauseResult, got %T", result)

	// Verify RestoreAutoFan was called.
	assert.True(t, hw.restored)

	// Verify controller is now inactive.
	fc.mu.Lock()
	assert.False(t, fc.active)
	fc.mu.Unlock()
}

// --- resume command tests ---

func TestHandleCommand_Resume(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	// First pause.
	fc.HandleCommand("pause", nil)

	// Then resume.
	result := fc.HandleCommand("resume", nil)

	rr, ok := result.(*output.ResumeResult)
	require.True(t, ok, "expected ResumeResult, got %T", result)
	assert.Equal(t, "default", rr.StrategyName)
	assert.True(t, rr.IsDefault)

	// Verify controller is now active.
	fc.mu.Lock()
	assert.True(t, fc.active)
	fc.mu.Unlock()
}

func TestHandleCommand_ResumeWithOverride(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	// Set override, pause, then resume.
	fc.HandleCommand("use", []string{"aggressive"})
	fc.HandleCommand("pause", nil)
	result := fc.HandleCommand("resume", nil)

	rr, ok := result.(*output.ResumeResult)
	require.True(t, ok, "expected ResumeResult, got %T", result)
	assert.Equal(t, "aggressive", rr.StrategyName)
	assert.False(t, rr.IsDefault)
}

// --- print command tests ---

func TestHandleCommand_PrintAll(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("print", []string{"all"})

	sr, ok := result.(*output.StatusResult)
	require.True(t, ok, "expected StatusResult, got %T", result)
	assert.Equal(t, "default", sr.StrategyName)
	assert.True(t, sr.IsDefault)
	assert.True(t, sr.Active)
}

func TestHandleCommand_PrintActive(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("print", []string{"active"})

	par, ok := result.(*output.PrintActiveResult)
	require.True(t, ok, "expected PrintActiveResult, got %T", result)
	assert.True(t, par.Active)
}

func TestHandleCommand_PrintCurrent(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("print", []string{"current"})

	pcr, ok := result.(*output.PrintCurrentResult)
	require.True(t, ok, "expected PrintCurrentResult, got %T", result)
	assert.Equal(t, "default", pcr.StrategyName)
	assert.True(t, pcr.IsDefault)
}

func TestHandleCommand_PrintList(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("print", []string{"list"})

	plr, ok := result.(*output.PrintListResult)
	require.True(t, ok, "expected PrintListResult, got %T", result)
	assert.Equal(t, []string{"aggressive", "battery", "default"}, plr.Strategies)
}

func TestHandleCommand_PrintSpeed(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("print", []string{"speed"})

	psr, ok := result.(*output.PrintSpeedResult)
	require.True(t, ok, "expected PrintSpeedResult, got %T", result)
	assert.Equal(t, 0, psr.Speed) // No ticks have run, speed is 0.
}

func TestHandleCommand_PrintDefaultsToAll(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("print", nil)

	_, ok := result.(*output.StatusResult)
	require.True(t, ok, "expected StatusResult for default print, got %T", result)
}

func TestHandleCommand_PrintInvalidSelection(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("print", []string{"invalid"})

	errResult, ok := result.(*output.ErrorResult)
	require.True(t, ok, "expected ErrorResult, got %T", result)
	assert.Contains(t, errResult.Reason, "unknown print selection")
}

// --- unknown command test ---

func TestHandleCommand_UnknownCommand(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("nosuchcmd", nil)

	errResult, ok := result.(*output.ErrorResult)
	require.True(t, ok, "expected ErrorResult, got %T", result)
	assert.Contains(t, errResult.Reason, "unknown command")
}

// --- reload command tests ---

func TestHandleCommand_ReloadSuccess(t *testing.T) {
	t.Parallel()

	// Write a valid config to a temp file.
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")
	writeTestConfig(t, cfgPath, &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "battery",
		Strategies: map[string]config.StrategyDef{
			"default": {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			"battery": {FanSpeedUpdateFrequency: 3, SpeedCurve: []config.SpeedPoint{{Temp: 40, Speed: 20}}},
		},
	})

	hw := &mockHW{temperature: 50, onAC: true}
	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	fc := New(hw, cfg, output.FormatNatural)
	result := fc.HandleCommand("reload", nil)

	rr, ok := result.(*output.ReloadResult)
	require.True(t, ok, "expected ReloadResult, got %T", result)
	assert.Equal(t, "default", rr.StrategyName)
	assert.True(t, rr.IsDefault)
}

func TestHandleCommand_ReloadWithOverridePreserved(t *testing.T) {
	t.Parallel()

	// Write a config that includes the "aggressive" strategy.
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")
	writeTestConfig(t, cfgPath, &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "",
		Strategies: map[string]config.StrategyDef{
			"default":    {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			"aggressive": {FanSpeedUpdateFrequency: 2, SpeedCurve: []config.SpeedPoint{{Temp: 30, Speed: 50}}},
		},
	})

	hw := &mockHW{temperature: 50, onAC: true}
	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	fc := New(hw, cfg, output.FormatNatural)

	// Set override to "aggressive".
	fc.HandleCommand("use", []string{"aggressive"})

	// Reload (override strategy still exists in config).
	result := fc.HandleCommand("reload", nil)

	rr, ok := result.(*output.ReloadResult)
	require.True(t, ok, "expected ReloadResult, got %T", result)
	assert.Equal(t, "aggressive", rr.StrategyName)
	assert.False(t, rr.IsDefault)

	// Override should still be set.
	fc.mu.Lock()
	require.NotNil(t, fc.override)
	assert.Equal(t, "aggressive", fc.override.Name)
	fc.mu.Unlock()
}

func TestHandleCommand_ReloadOverrideCleared(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	// Initial config has "aggressive".
	writeTestConfig(t, cfgPath, &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "",
		Strategies: map[string]config.StrategyDef{
			"default":    {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			"aggressive": {FanSpeedUpdateFrequency: 2, SpeedCurve: []config.SpeedPoint{{Temp: 30, Speed: 50}}},
		},
	})

	hw := &mockHW{temperature: 50, onAC: true}
	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	fc := New(hw, cfg, output.FormatNatural)

	// Set override to "aggressive".
	fc.HandleCommand("use", []string{"aggressive"})

	// Now rewrite config without "aggressive".
	writeTestConfig(t, cfgPath, &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "",
		Strategies: map[string]config.StrategyDef{
			"default": {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
		},
	})

	// Reload should clear override since "aggressive" no longer exists.
	result := fc.HandleCommand("reload", nil)

	rr, ok := result.(*output.ReloadResult)
	require.True(t, ok, "expected ReloadResult, got %T", result)
	assert.Equal(t, "default", rr.StrategyName)
	assert.True(t, rr.IsDefault)

	// Override cleared.
	fc.mu.Lock()
	assert.Nil(t, fc.override)
	fc.mu.Unlock()
}

func TestHandleCommand_ReloadInvalidConfig(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	// Write a valid config first.
	writeTestConfig(t, cfgPath, &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "",
		Strategies: map[string]config.StrategyDef{
			"default": {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
		},
	})

	hw := &mockHW{temperature: 50, onAC: true}
	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	fc := New(hw, cfg, output.FormatNatural)

	// Overwrite config with invalid JSON.
	err = os.WriteFile(cfgPath, []byte("{invalid"), 0644)
	require.NoError(t, err)

	result := fc.HandleCommand("reload", nil)

	errResult, ok := result.(*output.ErrorResult)
	require.True(t, ok, "expected ErrorResult, got %T", result)
	assert.Contains(t, errResult.Reason, "reload failed")
}

// --- set_config command tests ---

func TestHandleCommand_SetConfigValid(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	// Write initial config.
	writeTestConfig(t, cfgPath, &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "",
		Strategies: map[string]config.StrategyDef{
			"default": {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
		},
	})

	hw := &mockHW{temperature: 50, onAC: true}
	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	fc := New(hw, cfg, output.FormatNatural)

	// Set new valid config.
	newCfgJSON := `{"$schema":"./config.schema.json","defaultStrategy":"cool","strategyOnDischarging":"","strategies":{"cool":{"fanSpeedUpdateFrequency":4,"speedCurve":[{"temp":45,"speed":25}]}}}`
	result := fc.HandleCommand("set_config", []string{newCfgJSON})

	scr, ok := result.(*output.SetConfigResult)
	require.True(t, ok, "expected SetConfigResult, got %T", result)
	assert.Equal(t, "cool", scr.StrategyName)
	assert.True(t, scr.IsDefault)
}

func TestHandleCommand_SetConfigInvalidJSON(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("set_config", []string{"{not valid json"})

	errResult, ok := result.(*output.ErrorResult)
	require.True(t, ok, "expected ErrorResult, got %T", result)
	assert.Contains(t, errResult.Reason, "set_config failed")
}

func TestHandleCommand_SetConfigNoArgs(t *testing.T) {
	t.Parallel()
	fc, _ := newTestController(t)

	result := fc.HandleCommand("set_config", []string{})

	errResult, ok := result.(*output.ErrorResult)
	require.True(t, ok, "expected ErrorResult, got %T", result)
	assert.Contains(t, errResult.Reason, "requires a JSON configuration string")
}

func TestHandleCommand_SetConfigOverrideReResolved(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	// Write initial config with "aggressive".
	writeTestConfig(t, cfgPath, &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "",
		Strategies: map[string]config.StrategyDef{
			"default":    {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			"aggressive": {FanSpeedUpdateFrequency: 2, SpeedCurve: []config.SpeedPoint{{Temp: 30, Speed: 50}}},
		},
	})

	hw := &mockHW{temperature: 50, onAC: true}
	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	fc := New(hw, cfg, output.FormatNatural)

	// Set override to "aggressive".
	fc.HandleCommand("use", []string{"aggressive"})

	// set_config with new config that still has "aggressive" (but different curve).
	newCfgJSON := `{"$schema":"./config.schema.json","defaultStrategy":"default","strategyOnDischarging":"","strategies":{"default":{"fanSpeedUpdateFrequency":5,"speedCurve":[{"temp":50,"speed":30}]},"aggressive":{"fanSpeedUpdateFrequency":1,"speedCurve":[{"temp":20,"speed":80}]}}}`
	result := fc.HandleCommand("set_config", []string{newCfgJSON})

	scr, ok := result.(*output.SetConfigResult)
	require.True(t, ok, "expected SetConfigResult, got %T", result)
	assert.Equal(t, "aggressive", scr.StrategyName)
	assert.False(t, scr.IsDefault)

	// Verify override was re-resolved with updated definition.
	fc.mu.Lock()
	require.NotNil(t, fc.override)
	assert.Equal(t, "aggressive", fc.override.Name)
	assert.Equal(t, 1, fc.override.FanSpeedUpdateFrequency)
	fc.mu.Unlock()
}

func TestHandleCommand_SetConfigOverrideCleared(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	// Write initial config with "aggressive".
	writeTestConfig(t, cfgPath, &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "",
		Strategies: map[string]config.StrategyDef{
			"default":    {FanSpeedUpdateFrequency: 5, SpeedCurve: []config.SpeedPoint{{Temp: 50, Speed: 30}}},
			"aggressive": {FanSpeedUpdateFrequency: 2, SpeedCurve: []config.SpeedPoint{{Temp: 30, Speed: 50}}},
		},
	})

	hw := &mockHW{temperature: 50, onAC: true}
	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	fc := New(hw, cfg, output.FormatNatural)

	// Set override to "aggressive".
	fc.HandleCommand("use", []string{"aggressive"})

	// set_config with a config that does NOT contain "aggressive" → override cleared.
	newCfgJSON := `{"$schema":"./config.schema.json","defaultStrategy":"calm","strategyOnDischarging":"","strategies":{"calm":{"fanSpeedUpdateFrequency":10,"speedCurve":[{"temp":60,"speed":15}]}}}`
	result := fc.HandleCommand("set_config", []string{newCfgJSON})

	scr, ok := result.(*output.SetConfigResult)
	require.True(t, ok, "expected SetConfigResult, got %T", result)
	assert.Equal(t, "calm", scr.StrategyName)
	assert.True(t, scr.IsDefault)

	// Override should be nil.
	fc.mu.Lock()
	assert.Nil(t, fc.override)
	fc.mu.Unlock()
}

// --- helper ---

func writeTestConfig(t *testing.T, path string, data *config.ConfigData) {
	t.Helper()
	raw, err := json.MarshalIndent(data, "", "    ")
	require.NoError(t, err)
	err = os.WriteFile(path, raw, 0644)
	require.NoError(t, err)
}
