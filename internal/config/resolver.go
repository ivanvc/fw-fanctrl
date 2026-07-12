package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ivanvc/fw-fanctrl/internal/resources"
)

const (
	configSubPath = "fw-fanctrl/config.json"
	etcConfigPath = "/etc/fw-fanctrl/config.json"
)

// etcPath is the system config path, overridable in tests.
var etcPath = etcConfigPath

// ResolvePath determines the configuration file path to use.
// If configFlag is non-empty, it is returned directly.
// Otherwise, the function checks standard paths in XDG order and returns the
// first existing file. If no file exists, it copies the embedded default config
// to the first writable path in the resolution order.
func ResolvePath(configFlag string) (string, error) {
	if configFlag != "" {
		return configFlag, nil
	}

	candidates := buildCandidates()

	// Return the first path where a file already exists.
	for _, path := range candidates {
		if fileExists(path) {
			return path, nil
		}
	}

	// No config file found — copy embedded default to first writable path.
	for _, path := range candidates {
		if err := writeDefault(path); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("no writable configuration path found; tried: %v", candidates)
}

// buildCandidates returns the ordered list of config file paths to check.
// System path (/etc) is checked first since the daemon typically runs as a
// root systemd service. XDG paths follow for user-level service setups.
func buildCandidates() []string {
	var candidates []string

	candidates = append(candidates, etcPath)

	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		candidates = append(candidates, filepath.Join(xdg, configSubPath))
	}

	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".config", configSubPath))
	}

	return candidates
}

// fileExists reports whether a regular file exists at path.
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// writeDefault creates parent directories and writes the embedded default config to path.
func writeDefault(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, resources.DefaultConfig, 0644)
}
