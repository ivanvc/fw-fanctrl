package internal_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ivanvc/fw-fanctrl/internal/config"
	"github.com/ivanvc/fw-fanctrl/internal/controller"
	"github.com/ivanvc/fw-fanctrl/internal/hardware"
	"github.com/ivanvc/fw-fanctrl/internal/output"
	"github.com/ivanvc/fw-fanctrl/internal/socket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockHardware implements hardware.HardwareController for integration tests.
type mockHardware struct {
	temperature   float64
	onAC          bool
	speeds        []int
	restored      bool
	restoreCount  int
	tempCallCount int
}

var _ hardware.HardwareController = (*mockHardware)(nil)

func (m *mockHardware) GetTemperature() (float64, error) {
	m.tempCallCount++
	return m.temperature, nil
}

func (m *mockHardware) SetSpeed(speed int) error {
	m.speeds = append(m.speeds, speed)
	return nil
}

func (m *mockHardware) IsOnAC() (bool, error) {
	return m.onAC, nil
}

func (m *mockHardware) RestoreAutoFan() error {
	m.restored = true
	m.restoreCount++
	return nil
}

// testConfig creates a valid config file at the given path and returns a loaded Configuration.
func testConfig(t *testing.T, path string) *config.Configuration {
	t.Helper()
	data := &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "battery",
		Strategies: map[string]config.StrategyDef{
			"default": {
				FanSpeedUpdateFrequency: 1,
				MovingAverageInterval:   5,
				SpeedCurve:              []config.SpeedPoint{{Temp: 40, Speed: 20}, {Temp: 80, Speed: 100}},
			},
			"battery": {
				FanSpeedUpdateFrequency: 2,
				MovingAverageInterval:   10,
				SpeedCurve:              []config.SpeedPoint{{Temp: 40, Speed: 10}, {Temp: 80, Speed: 80}},
			},
			"aggressive": {
				FanSpeedUpdateFrequency: 1,
				MovingAverageInterval:   3,
				SpeedCurve:              []config.SpeedPoint{{Temp: 30, Speed: 50}, {Temp: 60, Speed: 100}},
			},
		},
	}
	writeConfig(t, path, data)
	cfg, err := config.Load(path)
	require.NoError(t, err)
	return cfg
}

// writeConfig marshals and writes a ConfigData to the given path.
func writeConfig(t *testing.T, path string, data *config.ConfigData) {
	t.Helper()
	raw, err := json.MarshalIndent(data, "", "    ")
	require.NoError(t, err)
	err = os.WriteFile(path, raw, 0644)
	require.NoError(t, err)
}

// daemonHandle holds the cancel function and error channel for a running daemon.
type daemonHandle struct {
	cancel context.CancelFunc
	errCh  <-chan error
}

// stop cancels the context and waits for the daemon goroutine to exit.
func (d *daemonHandle) stop(t *testing.T) error {
	t.Helper()
	d.cancel()
	select {
	case err := <-d.errCh:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("daemon did not shut down within timeout")
		return nil
	}
}

// startDaemon starts the fan controller in a goroutine with a cancellable context
// and returns a daemonHandle for stopping it.
func startDaemon(t *testing.T, fc *controller.FanController) *daemonHandle {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- fc.Run(ctx, true) // silent mode for tests
	}()
	return &daemonHandle{cancel: cancel, errCh: errCh}
}

// startSocketServer creates and starts a socket server at the given path using
// the FanController's HandleCommand as the handler.
func startSocketServer(t *testing.T, sockPath string, fc *controller.FanController) *socket.Server {
	t.Helper()
	srv := socket.NewServer(sockPath, fc.HandleCommand, output.FormatNatural)
	err := srv.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = srv.Stop()
	})
	return srv
}

// TestIntegration_DaemonStartupAndShutdown verifies the full daemon startup with
// mocked hardware and clean shutdown on context cancellation.
// Validates: Requirements 8.5, 11.1, 11.7
func TestIntegration_DaemonStartupAndShutdown(t *testing.T) {
	t.Parallel()

	hw := &mockHardware{temperature: 55, onAC: true}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := testConfig(t, cfgPath)

	fc := controller.New(hw, cfg, output.FormatNatural)

	daemon := startDaemon(t, fc)

	// The ticker fires every 1 second, so wait slightly over 1s to ensure at least one tick.
	time.Sleep(1200 * time.Millisecond)

	// Cancel context (simulating SIGTERM) and verify clean return.
	err := daemon.stop(t)
	assert.NoError(t, err, "Run should return nil on clean shutdown")

	// Verify the daemon was actually running (GetTemperature was called).
	assert.Greater(t, hw.tempCallCount, 0, "GetTemperature should have been called at least once")
}

// TestIntegration_SendCommandsViaSocket verifies that commands sent via a real
// socket client are dispatched correctly and produce expected responses.
// Validates: Requirements 8.5, 8.9, 11.5, 11.6
func TestIntegration_SendCommandsViaSocket(t *testing.T) {
	t.Parallel()

	hw := &mockHardware{temperature: 60, onAC: true}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := testConfig(t, cfgPath)
	sockPath := filepath.Join(t.TempDir(), "test.sock")

	fc := controller.New(hw, cfg, output.FormatNatural)

	daemon := startDaemon(t, fc)
	startSocketServer(t, sockPath, fc)

	// Wait for daemon to run at least one tick.
	time.Sleep(1200 * time.Millisecond)

	client := socket.NewClient(sockPath)

	// Test "use aggressive" command.
	resp, err := client.Send("use aggressive")
	require.NoError(t, err)
	assert.Contains(t, resp, "Strategy in use: 'aggressive'")
	assert.Contains(t, resp, "Default: false")

	// Test "print speed" command.
	resp, err = client.Send("print speed")
	require.NoError(t, err)
	assert.Contains(t, resp, "Current fan speed:")

	// Test "reset" command.
	resp, err = client.Send("reset")
	require.NoError(t, err)
	assert.Contains(t, resp, "Strategy reset to default!")
	assert.Contains(t, resp, "default")
	assert.Contains(t, resp, "Default: true")

	// Test "print current" command.
	resp, err = client.Send("print current")
	require.NoError(t, err)
	assert.Contains(t, resp, "Strategy in use: 'default'")

	// Clean shutdown.
	err = daemon.stop(t)
	assert.NoError(t, err)
}

// TestIntegration_PauseResumeCycle verifies pause/resume behavior via socket
// including RestoreAutoFan being called on pause.
// Validates: Requirements 11.5, 11.6, 12.5
func TestIntegration_PauseResumeCycle(t *testing.T) {
	t.Parallel()

	hw := &mockHardware{temperature: 50, onAC: true}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := testConfig(t, cfgPath)
	sockPath := filepath.Join(t.TempDir(), "test.sock")

	fc := controller.New(hw, cfg, output.FormatNatural)

	daemon := startDaemon(t, fc)
	startSocketServer(t, sockPath, fc)

	// Wait for daemon to be running.
	time.Sleep(1200 * time.Millisecond)

	client := socket.NewClient(sockPath)

	// Send pause.
	resp, err := client.Send("pause")
	require.NoError(t, err)
	assert.Contains(t, resp, "Service paused")
	assert.Contains(t, resp, "hardware fan control will take over")

	// Verify RestoreAutoFan was called.
	assert.True(t, hw.restored, "RestoreAutoFan should have been called on pause")
	assert.Equal(t, 1, hw.restoreCount)

	// Verify the controller reports inactive.
	resp, err = client.Send("print active")
	require.NoError(t, err)
	assert.Contains(t, resp, "Active: false")

	// Send resume.
	resp, err = client.Send("resume")
	require.NoError(t, err)
	assert.Contains(t, resp, "Service resumed!")
	assert.Contains(t, resp, "default")

	// Verify the controller reports active again.
	resp, err = client.Send("print active")
	require.NoError(t, err)
	assert.Contains(t, resp, "Active: true")

	// Clean shutdown.
	err = daemon.stop(t)
	assert.NoError(t, err)
}

// TestIntegration_ConfigReload verifies that config reload via socket picks up
// new strategies from the file.
// Validates: Requirements 8.5, 8.9, 11.1
func TestIntegration_ConfigReload(t *testing.T) {
	t.Parallel()

	hw := &mockHardware{temperature: 55, onAC: true}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := testConfig(t, cfgPath)
	sockPath := filepath.Join(t.TempDir(), "test.sock")

	fc := controller.New(hw, cfg, output.FormatNatural)

	daemon := startDaemon(t, fc)
	startSocketServer(t, sockPath, fc)

	// Wait for daemon to be running.
	time.Sleep(1200 * time.Millisecond)

	client := socket.NewClient(sockPath)

	// Verify "silent" strategy doesn't exist yet.
	resp, err := client.Send("use silent")
	require.NoError(t, err)
	assert.Contains(t, resp, "[Error]")
	assert.Contains(t, resp, "not found")

	// Modify the config file to add a "silent" strategy.
	newData := &config.ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       "default",
		StrategyOnDischarging: "battery",
		Strategies: map[string]config.StrategyDef{
			"default": {
				FanSpeedUpdateFrequency: 1,
				MovingAverageInterval:   5,
				SpeedCurve:              []config.SpeedPoint{{Temp: 40, Speed: 20}, {Temp: 80, Speed: 100}},
			},
			"battery": {
				FanSpeedUpdateFrequency: 2,
				MovingAverageInterval:   10,
				SpeedCurve:              []config.SpeedPoint{{Temp: 40, Speed: 10}, {Temp: 80, Speed: 80}},
			},
			"aggressive": {
				FanSpeedUpdateFrequency: 1,
				MovingAverageInterval:   3,
				SpeedCurve:              []config.SpeedPoint{{Temp: 30, Speed: 50}, {Temp: 60, Speed: 100}},
			},
			"silent": {
				FanSpeedUpdateFrequency: 3,
				MovingAverageInterval:   10,
				SpeedCurve:              []config.SpeedPoint{{Temp: 50, Speed: 5}, {Temp: 90, Speed: 40}},
			},
		},
	}
	writeConfig(t, cfgPath, newData)

	// Send reload command.
	resp, err = client.Send("reload")
	require.NoError(t, err)
	assert.Contains(t, resp, "Reloaded with success!")

	// Now "use silent" should work.
	resp, err = client.Send("use silent")
	require.NoError(t, err)
	assert.Contains(t, resp, "Strategy in use: 'silent'")
	assert.Contains(t, resp, "Default: false")

	// Verify it appears in the strategy list.
	resp, err = client.Send("print list")
	require.NoError(t, err)
	assert.Contains(t, resp, "silent")

	// Clean shutdown.
	err = daemon.stop(t)
	assert.NoError(t, err)
}

// TestIntegration_SetConfigViaSocket verifies that set_config replaces the active
// configuration via socket command.
// Validates: Requirements 8.5, 8.9, 11.7
func TestIntegration_SetConfigViaSocket(t *testing.T) {
	t.Parallel()

	hw := &mockHardware{temperature: 50, onAC: true}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := testConfig(t, cfgPath)
	sockPath := filepath.Join(t.TempDir(), "test.sock")

	fc := controller.New(hw, cfg, output.FormatNatural)

	daemon := startDaemon(t, fc)
	startSocketServer(t, sockPath, fc)

	// Wait for daemon to be running.
	time.Sleep(1200 * time.Millisecond)

	client := socket.NewClient(sockPath)

	// Send set_config with a new configuration that has a different default strategy.
	newCfg := `{"$schema":"./config.schema.json","defaultStrategy":"eco","strategyOnDischarging":"","strategies":{"eco":{"fanSpeedUpdateFrequency":2,"movingAverageInterval":10,"speedCurve":[{"temp":45,"speed":15},{"temp":75,"speed":60}]}}}`

	// The socket shell tokenizer handles single-quoted strings, so wrap JSON in single quotes.
	resp, err := client.Send("set_config '" + newCfg + "'")
	require.NoError(t, err)
	assert.Contains(t, resp, "Configuration updated with success")
	assert.Contains(t, resp, "eco")

	// Verify the new strategy is active.
	resp, err = client.Send("print current")
	require.NoError(t, err)
	assert.Contains(t, resp, "eco")
	assert.Contains(t, resp, "Default: true")

	// Verify the config was persisted to disk.
	raw, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	assert.True(t, strings.Contains(string(raw), "eco"), "persisted config should contain 'eco' strategy")

	// Clean shutdown.
	err = daemon.stop(t)
	assert.NoError(t, err)
}
