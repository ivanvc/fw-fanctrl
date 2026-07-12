package cli

import (
	"fmt"
	"strings"

	"github.com/ivanvc/fw-fanctrl/internal/output"
)

// Args is populated from cobra command parsing and viper flag binding.
// Each subcommand's RunE function builds an Args value from its flags/args.
type Args struct {
	SocketController string
	OutputFormat     output.Format
	Command          string

	// run-specific
	ConfigPath         string
	Silent             bool
	HardwareController string
	Strategy           string

	// print-specific
	PrintSelection string

	// set_config-specific
	ProvidedConfig string
}

// parseOutputFormat converts a string to output.Format.
func parseOutputFormat(s string) (output.Format, error) {
	switch strings.ToUpper(s) {
	case "NATURAL":
		return output.FormatNatural, nil
	case "JSON":
		return output.FormatJSON, nil
	default:
		return output.FormatNatural, fmt.Errorf("invalid output format %q: must be NATURAL or JSON", s)
	}
}
