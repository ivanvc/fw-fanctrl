package hardware

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

var (
	tempPattern  = regexp.MustCompile(`:\s*(\d+)\sC`)
	powerPattern = regexp.MustCompile(`AC\sis:\s*connected`)
)

// FrameworkToolController implements HardwareController by executing the
// framework_tool binary with the appropriate flags.
type FrameworkToolController struct {
	// BinaryPath is the path (or name) of the framework_tool executable.
	// Defaults to "framework_tool" if empty.
	BinaryPath string
}

// NewFrameworkToolController returns a FrameworkToolController using the default
// binary name "framework_tool".
func NewFrameworkToolController() *FrameworkToolController {
	return &FrameworkToolController{BinaryPath: "framework_tool"}
}

// GetTemperature executes `framework_tool --thermal` with a 5-second timeout,
// parses all temperature values matching the pattern `:\s*(\d+)\sC`, and returns
// the highest non-zero value. Falls back to 50°C on any failure.
func (c *FrameworkToolController) GetTemperature() (float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, c.binaryPath(), "--thermal").Output() // #nosec G204 -- binaryPath is a fixed operator-configured value, not attacker input
	if err != nil {
		return 50, err
	}

	return ParseTemperature(string(out)), nil
}

// ParseTemperature extracts temperature values from framework_tool --thermal
// output. It finds all matches of the pattern `:\s*(\d+)\sC`, returns the
// highest non-zero integer value found. If no non-zero values are found (or no
// matches at all), it returns the safety fallback of 50.
func ParseTemperature(output string) float64 {
	matches := tempPattern.FindAllStringSubmatch(output, -1)
	if len(matches) == 0 {
		return 50
	}

	var maxTemp int
	for _, match := range matches {
		val, err := strconv.Atoi(match[1])
		if err != nil {
			continue
		}
		if val > maxTemp {
			maxTemp = val
		}
	}

	if maxTemp == 0 {
		return 50
	}

	return float64(maxTemp)
}

// SetSpeed executes `framework_tool --fansetduty <speed>` to set the fan duty cycle.
func (c *FrameworkToolController) SetSpeed(speed int) error {
	return exec.Command(c.binaryPath(), "--fansetduty", fmt.Sprintf("%d", speed)).Run() // #nosec G204 -- binaryPath is a fixed operator-configured value, not attacker input
}

// IsOnAC executes `framework_tool --power` and checks if the output contains
// "AC is: connected". Returns false (battery) on any failure.
func (c *FrameworkToolController) IsOnAC() (bool, error) {
	out, err := exec.Command(c.binaryPath(), "--power").Output() // #nosec G204 -- binaryPath is a fixed operator-configured value, not attacker input
	if err != nil {
		return false, err
	}

	return powerPattern.MatchString(string(out)), nil
}

// RestoreAutoFan executes `framework_tool --autofanctrl` to restore automatic
// fan control managed by the EC.
func (c *FrameworkToolController) RestoreAutoFan() error {
	return exec.Command(c.binaryPath(), "--autofanctrl").Run() // #nosec G204 -- binaryPath is a fixed operator-configured value, not attacker input
}

// binaryPath returns the configured binary path, defaulting to "framework_tool".
func (c *FrameworkToolController) binaryPath() string {
	if c.BinaryPath == "" {
		return "framework_tool"
	}
	return c.BinaryPath
}
