// Package hardware provides an interface for interacting with laptop hardware
// (temperature sensors, fan control, power state) and a concrete implementation
// that shells out to Framework's `framework_tool` binary.
package hardware

// HardwareController abstracts hardware access for temperature reading,
// fan speed control, and power state detection.
type HardwareController interface {
	// GetTemperature returns the current CPU temperature in degrees Celsius.
	// On failure, implementations should return a safety fallback value.
	GetTemperature() (float64, error)

	// SetSpeed sets the fan duty cycle to the given percentage (0–100).
	SetSpeed(speed int) error

	// IsOnAC reports whether the system is currently on AC power.
	// On failure, implementations should default to false (battery).
	IsOnAC() (bool, error)

	// RestoreAutoFan restores the EC's automatic fan control algorithm.
	RestoreAutoFan() error
}
