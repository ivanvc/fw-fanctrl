package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolvePath_ConfigFlagReturnsDirectly(t *testing.T) {
	t.Parallel()

	path, err := ResolvePath("/some/explicit/path.json")
	require.NoError(t, err)
	assert.Equal(t, "/some/explicit/path.json", path)
}

func TestResolvePath_ConfigFlagEvenIfNotExists(t *testing.T) {
	t.Parallel()

	path, err := ResolvePath("/nonexistent/config.json")
	require.NoError(t, err)
	assert.Equal(t, "/nonexistent/config.json", path)
}

func TestResolvePath_XDGConfigHome(t *testing.T) {
	dir := t.TempDir()
	xdgDir := filepath.Join(dir, "xdg")
	configDir := filepath.Join(xdgDir, "fw-fanctrl")
	require.NoError(t, os.MkdirAll(configDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{}`), 0644))

	// Override etcPath so the real /etc file doesn't interfere.
	oldEtcPath := etcPath
	etcPath = filepath.Join(dir, "nonexistent-etc", "config.json")
	t.Cleanup(func() { etcPath = oldEtcPath })

	t.Setenv("XDG_CONFIG_HOME", xdgDir)

	path, err := ResolvePath("")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(xdgDir, "fw-fanctrl/config.json"), path)
}

func TestResolvePath_HomeDotConfig(t *testing.T) {
	dir := t.TempDir()
	// Create a fake home directory with .config/fw-fanctrl/config.json.
	homeDir := filepath.Join(dir, "home")
	configDir := filepath.Join(homeDir, ".config", "fw-fanctrl")
	require.NoError(t, os.MkdirAll(configDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{}`), 0644))

	// Override etcPath so the real /etc file doesn't interfere.
	oldEtcPath := etcPath
	etcPath = filepath.Join(dir, "nonexistent-etc", "config.json")
	t.Cleanup(func() { etcPath = oldEtcPath })

	// Clear XDG_CONFIG_HOME so it doesn't take precedence.
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", homeDir)

	path, err := ResolvePath("")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(homeDir, ".config", "fw-fanctrl/config.json"), path)
}

func TestResolvePath_XDGTakesPrecedenceOverHome(t *testing.T) {
	dir := t.TempDir()

	// Override etcPath so the real /etc file doesn't interfere.
	oldEtcPath := etcPath
	etcPath = filepath.Join(dir, "nonexistent-etc", "config.json")
	t.Cleanup(func() { etcPath = oldEtcPath })

	// Set up XDG path.
	xdgDir := filepath.Join(dir, "xdg")
	xdgConfigDir := filepath.Join(xdgDir, "fw-fanctrl")
	require.NoError(t, os.MkdirAll(xdgConfigDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(xdgConfigDir, "config.json"), []byte(`{"xdg": true}`), 0644))

	// Set up home path.
	homeDir := filepath.Join(dir, "home")
	homeConfigDir := filepath.Join(homeDir, ".config", "fw-fanctrl")
	require.NoError(t, os.MkdirAll(homeConfigDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(homeConfigDir, "config.json"), []byte(`{"home": true}`), 0644))

	t.Setenv("XDG_CONFIG_HOME", xdgDir)
	t.Setenv("HOME", homeDir)

	path, err := ResolvePath("")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(xdgDir, "fw-fanctrl/config.json"), path)
}

func TestResolvePath_CopiesDefaultWhenNoFileExists(t *testing.T) {
	dir := t.TempDir()
	xdgDir := filepath.Join(dir, "xdg")

	// Override etcPath so the real /etc file doesn't interfere.
	oldEtcPath := etcPath
	etcPath = filepath.Join(dir, "nonexistent-etc", "fw-fanctrl", "config.json")
	t.Cleanup(func() { etcPath = oldEtcPath })

	t.Setenv("XDG_CONFIG_HOME", xdgDir)
	// Point HOME somewhere that doesn't have a config either.
	t.Setenv("HOME", filepath.Join(dir, "empty-home"))

	path, err := ResolvePath("")
	require.NoError(t, err)

	// Should write to etcPath first (first writable candidate).
	// But since that dir doesn't exist and may not be writable, it falls through to XDG.
	// Actually etcPath dir doesn't exist so MkdirAll may succeed in temp. Let's check what was returned.
	assert.NotEmpty(t, path)

	// Verify the file was actually written.
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotEmpty(t, content)
}

func TestResolvePath_ErrorWhenNothingWritable(t *testing.T) {
	// Create a temp directory structure where nothing is writable.
	dir := t.TempDir()
	roDir := filepath.Join(dir, "readonly")
	require.NoError(t, os.MkdirAll(roDir, 0555))

	// Override etcPath to something inside the read-only dir.
	oldEtcPath := etcPath
	etcPath = filepath.Join(roDir, "etc", "fw-fanctrl", "config.json")
	t.Cleanup(func() { etcPath = oldEtcPath })

	t.Setenv("XDG_CONFIG_HOME", filepath.Join(roDir, "xdg"))
	t.Setenv("HOME", filepath.Join(roDir, "home"))

	_, err := ResolvePath("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no writable configuration path found")

	// Clean up: restore permissions so TempDir cleanup works.
	_ = os.Chmod(roDir, 0755)
}

func TestBuildCandidates_WithXDGSet(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/custom/xdg")
	t.Setenv("HOME", "/fakehome")

	oldEtcPath := etcPath
	etcPath = "/etc/fw-fanctrl/config.json"
	t.Cleanup(func() { etcPath = oldEtcPath })

	candidates := buildCandidates()

	assert.GreaterOrEqual(t, len(candidates), 3)
	assert.Equal(t, "/etc/fw-fanctrl/config.json", candidates[0])
	assert.Equal(t, "/custom/xdg/fw-fanctrl/config.json", candidates[1])
	assert.Equal(t, "/fakehome/.config/fw-fanctrl/config.json", candidates[2])
}

func TestBuildCandidates_WithoutXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/fakehome")

	oldEtcPath := etcPath
	etcPath = "/etc/fw-fanctrl/config.json"
	t.Cleanup(func() { etcPath = oldEtcPath })

	candidates := buildCandidates()

	assert.GreaterOrEqual(t, len(candidates), 2)
	assert.Equal(t, "/etc/fw-fanctrl/config.json", candidates[0])
	assert.Equal(t, "/fakehome/.config/fw-fanctrl/config.json", candidates[1])
}

func TestFileExists_True(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")
	require.NoError(t, os.WriteFile(path, []byte("{}"), 0644))

	assert.True(t, fileExists(path))
}

func TestFileExists_False(t *testing.T) {
	t.Parallel()

	assert.False(t, fileExists("/nonexistent/path"))
}

func TestFileExists_Directory(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	assert.False(t, fileExists(dir))
}
