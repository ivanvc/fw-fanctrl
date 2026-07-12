package output

// Format represents the output format for command results.
type Format int

const (
	// FormatNatural produces human-readable plain text output.
	FormatNatural Format = iota
	// FormatJSON produces machine-readable JSON output.
	FormatJSON
)
