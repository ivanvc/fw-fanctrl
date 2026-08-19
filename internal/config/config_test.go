package config

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validConfigJSON() string {
	return `{
		"$schema": "./config.schema.json",
		"defaultStrategy": "lazy",
		"strategyOnDischarging": "",
		"strategies": {
			"lazy": {
				"fanSpeedUpdateFrequency": 5,
				"movingAverageInterval": 30,
				"speedCurve": [
					{"temp": 0, "speed": 15},
					{"temp": 50, "speed": 15},
					{"temp": 85, "speed": 100}
				]
			},
			"agile": {
				"fanSpeedUpdateFrequency": 3,
				"movingAverageInterval": 15,
				"speedCurve": [
					{"temp": 0, "speed": 15},
					{"temp": 85, "speed": 100}
				]
			}
		}
	}`
}

func writeConfigFile(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, "config.json")
	err := os.WriteFile(path, []byte(content), 0600)
	if err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}
	return path
}

func TestLoad_ValidConfig(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Path != path {
		t.Errorf("expected Path %q, got %q", path, cfg.Path)
	}
	if cfg.Data.DefaultStrategy != "lazy" {
		t.Errorf("expected defaultStrategy %q, got %q", "lazy", cfg.Data.DefaultStrategy)
	}
	if cfg.Data.StrategyOnDischarging != "" {
		t.Errorf("expected empty strategyOnDischarging, got %q", cfg.Data.StrategyOnDischarging)
	}
	if len(cfg.Data.Strategies) != 2 {
		t.Errorf("expected 2 strategies, got %d", len(cfg.Data.Strategies))
	}
}

func TestLoad_MissingFile(t *testing.T) {
	t.Parallel()

	_, err := Load("/nonexistent/path/config.json")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoad_MalformedJSON(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, `{not valid json`)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

func TestLoad_InvalidDefaultStrategy(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	content := `{
		"$schema": "./config.schema.json",
		"defaultStrategy": "nonexistent",
		"strategyOnDischarging": "",
		"strategies": {
			"lazy": {"speedCurve": [{"temp": 0, "speed": 0}]}
		}
	}`
	path := writeConfigFile(t, dir, content)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid defaultStrategy, got nil")
	}
}

func TestLoad_InvalidDischargingStrategy(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	content := `{
		"$schema": "./config.schema.json",
		"defaultStrategy": "lazy",
		"strategyOnDischarging": "nonexistent",
		"strategies": {
			"lazy": {"speedCurve": [{"temp": 0, "speed": 0}]}
		}
	}`
	path := writeConfigFile(t, dir, content)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid strategyOnDischarging, got nil")
	}
}

func TestLoad_InjectsSchemaWhenMissing(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	content := `{
		"defaultStrategy": "lazy",
		"strategyOnDischarging": "",
		"strategies": {
			"lazy": {"speedCurve": [{"temp": 0, "speed": 0}]}
		}
	}`
	path := writeConfigFile(t, dir, content)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Data.Schema != DefaultSchemaValue {
		t.Errorf("expected $schema %q, got %q", DefaultSchemaValue, cfg.Data.Schema)
	}
}

func TestReload(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	// Modify the file on disk.
	newContent := `{
		"$schema": "./config.schema.json",
		"defaultStrategy": "agile",
		"strategyOnDischarging": "",
		"strategies": {
			"agile": {"speedCurve": [{"temp": 0, "speed": 20}]}
		}
	}`
	err = os.WriteFile(path, []byte(newContent), 0644)
	if err != nil {
		t.Fatalf("failed to write updated config: %v", err)
	}

	err = cfg.Reload()
	if err != nil {
		t.Fatalf("Reload returned error: %v", err)
	}

	if cfg.Data.DefaultStrategy != "agile" {
		t.Errorf("expected defaultStrategy %q after reload, got %q", "agile", cfg.Data.DefaultStrategy)
	}
}

func TestReplace_Valid(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	newJSON := `{
		"$schema": "./config.schema.json",
		"defaultStrategy": "fast",
		"strategyOnDischarging": "",
		"strategies": {
			"fast": {"speedCurve": [{"temp": 0, "speed": 100}]}
		}
	}`

	err = cfg.Replace(newJSON)
	if err != nil {
		t.Fatalf("Replace returned error: %v", err)
	}

	if cfg.Data.DefaultStrategy != "fast" {
		t.Errorf("expected defaultStrategy %q after replace, got %q", "fast", cfg.Data.DefaultStrategy)
	}
}

func TestReplace_Invalid(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	invalidJSON := `{
		"$schema": "./config.schema.json",
		"defaultStrategy": "missing",
		"strategyOnDischarging": "",
		"strategies": {
			"fast": {"speedCurve": [{"temp": 0, "speed": 100}]}
		}
	}`

	err = cfg.Replace(invalidJSON)
	if err == nil {
		t.Fatal("expected error for invalid Replace, got nil")
	}

	// Data should remain unchanged.
	if cfg.Data.DefaultStrategy != "lazy" {
		t.Errorf("data should remain unchanged after invalid Replace, got defaultStrategy %q", cfg.Data.DefaultStrategy)
	}
}

func TestSave(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	// Modify in memory.
	cfg.Data.DefaultStrategy = "agile"

	err = cfg.Save()
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	// Read back from disk and verify.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read saved file: %v", err)
	}

	var saved ConfigData
	err = json.Unmarshal(raw, &saved)
	if err != nil {
		t.Fatalf("failed to parse saved file: %v", err)
	}

	if saved.DefaultStrategy != "agile" {
		t.Errorf("expected saved defaultStrategy %q, got %q", "agile", saved.DefaultStrategy)
	}
}

func TestGetStrategy_Exists(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	strat, err := cfg.GetStrategy("lazy")
	if err != nil {
		t.Fatalf("GetStrategy returned error: %v", err)
	}

	if strat.FanSpeedUpdateFrequency != 5 {
		t.Errorf("expected FanSpeedUpdateFrequency 5, got %d", strat.FanSpeedUpdateFrequency)
	}
}

func TestGetStrategy_NotFound(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	_, err = cfg.GetStrategy("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent strategy, got nil")
	}
}

func TestGetDefaultStrategy(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	strat, err := cfg.GetDefaultStrategy()
	if err != nil {
		t.Fatalf("GetDefaultStrategy returned error: %v", err)
	}

	if strat.FanSpeedUpdateFrequency != 5 {
		t.Errorf("expected FanSpeedUpdateFrequency 5, got %d", strat.FanSpeedUpdateFrequency)
	}
}

func TestGetDischargingStrategy_Empty(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	// strategyOnDischarging is empty, should fall back to default.
	strat, err := cfg.GetDischargingStrategy()
	if err != nil {
		t.Fatalf("GetDischargingStrategy returned error: %v", err)
	}

	// Default is "lazy" which has FanSpeedUpdateFrequency 5.
	if strat.FanSpeedUpdateFrequency != 5 {
		t.Errorf("expected FanSpeedUpdateFrequency 5 (fallback to default), got %d", strat.FanSpeedUpdateFrequency)
	}
}

func TestGetDischargingStrategy_Set(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	content := `{
		"$schema": "./config.schema.json",
		"defaultStrategy": "lazy",
		"strategyOnDischarging": "agile",
		"strategies": {
			"lazy": {
				"fanSpeedUpdateFrequency": 5,
				"movingAverageInterval": 30,
				"speedCurve": [{"temp": 0, "speed": 15}]
			},
			"agile": {
				"fanSpeedUpdateFrequency": 3,
				"movingAverageInterval": 15,
				"speedCurve": [{"temp": 0, "speed": 20}]
			}
		}
	}`
	path := writeConfigFile(t, dir, content)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	strat, err := cfg.GetDischargingStrategy()
	if err != nil {
		t.Fatalf("GetDischargingStrategy returned error: %v", err)
	}

	if strat.FanSpeedUpdateFrequency != 3 {
		t.Errorf("expected FanSpeedUpdateFrequency 3 (agile), got %d", strat.FanSpeedUpdateFrequency)
	}
}

func TestStrategyNames(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeConfigFile(t, dir, validConfigJSON())

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	names := cfg.StrategyNames()
	if len(names) != 2 {
		t.Fatalf("expected 2 strategy names, got %d", len(names))
	}

	// Sorted alphabetically.
	if names[0] != "agile" || names[1] != "lazy" {
		t.Errorf("expected sorted names [agile, lazy], got %v", names)
	}
}

// Feature: go-rewrite, Property 1: Configuration Validation Round-Trip
// For any valid ConfigData, serializing to JSON then parsing/validating produces equivalent ConfigData.
// Validates: Requirements 2.4, 2.9
func TestProperty_ConfigValidationRoundTrip(t *testing.T) {
	t.Parallel()

	const iterations = 100
	rng := rand.New(rand.NewSource(42))

	for i := range iterations {
		cfg := generateValidConfigData(rng)

		// Serialize to JSON.
		raw, err := json.Marshal(cfg)
		require.NoError(t, err, "iteration %d: failed to marshal ConfigData", i)

		// Write to a temp file and load through the standard path.
		dir := t.TempDir()
		path := filepath.Join(dir, "config.json")
		err = os.WriteFile(path, raw, 0644)
		require.NoError(t, err, "iteration %d: failed to write config file", i)

		loaded, err := Load(path)
		require.NoError(t, err, "iteration %d: Load failed for valid config: %s", i, string(raw))

		// Assert equivalence.
		assert.Equal(t, cfg.DefaultStrategy, loaded.Data.DefaultStrategy,
			"iteration %d: DefaultStrategy mismatch", i)
		assert.Equal(t, cfg.StrategyOnDischarging, loaded.Data.StrategyOnDischarging,
			"iteration %d: StrategyOnDischarging mismatch", i)
		assert.Equal(t, cfg.Schema, loaded.Data.Schema,
			"iteration %d: Schema mismatch", i)
		assert.Len(t, loaded.Data.Strategies, len(cfg.Strategies),
			"iteration %d: strategy count mismatch", i)

		for name, origStrat := range cfg.Strategies {
			loadedStrat, ok := loaded.Data.Strategies[name]
			assert.True(t, ok, "iteration %d: strategy %q missing after round-trip", i, name)
			if !ok {
				continue
			}
			assert.Equal(t, origStrat.FanSpeedUpdateFrequency, loadedStrat.FanSpeedUpdateFrequency,
				"iteration %d: strategy %q FanSpeedUpdateFrequency mismatch", i, name)
			assert.Equal(t, origStrat.MovingAverageInterval, loadedStrat.MovingAverageInterval,
				"iteration %d: strategy %q MovingAverageInterval mismatch", i, name)
			require.Len(t, loadedStrat.SpeedCurve, len(origStrat.SpeedCurve),
				"iteration %d: strategy %q SpeedCurve length mismatch", i, name)
			for j, origPt := range origStrat.SpeedCurve {
				loadedPt := loadedStrat.SpeedCurve[j]
				assert.Equal(t, origPt.Speed, loadedPt.Speed,
					"iteration %d: strategy %q point %d speed mismatch", i, name, j)
				assert.InDelta(t, origPt.Temp, loadedPt.Temp, 0.001,
					"iteration %d: strategy %q point %d temp mismatch", i, name, j)
			}
		}
	}
}

// generateValidConfigData creates a random but valid ConfigData struct.
func generateValidConfigData(rng *rand.Rand) *ConfigData {
	// Generate 1-5 strategy names.
	numStrategies := rng.Intn(5) + 1
	strategyNames := make([]string, numStrategies)
	strategies := make(map[string]StrategyDef, numStrategies)

	for i := range numStrategies {
		name := randomStrategyKey(rng)
		// Ensure uniqueness.
		for _, existing := range strategyNames[:i] {
			if name == existing {
				name += randomAlphaChar(rng)
			}
		}
		strategyNames[i] = name
		strategies[name] = generateValidStrategy(rng)
	}

	// Pick defaultStrategy from existing keys.
	defaultStrategy := strategyNames[rng.Intn(numStrategies)]

	// strategyOnDischarging: 50% chance empty, 50% chance a valid key.
	var dischargingStrategy string
	if rng.Intn(2) == 0 && numStrategies > 0 {
		dischargingStrategy = strategyNames[rng.Intn(numStrategies)]
	}

	return &ConfigData{
		Schema:                "./config.schema.json",
		DefaultStrategy:       defaultStrategy,
		StrategyOnDischarging: dischargingStrategy,
		Strategies:            strategies,
	}
}

// generateValidStrategy creates a random valid StrategyDef.
func generateValidStrategy(rng *rand.Rand) StrategyDef {
	// fanSpeedUpdateFrequency: 1-10 (or 0 = omitted).
	freq := rng.Intn(10) + 1
	// movingAverageInterval: 1-100 (or 0 = omitted).
	interval := rng.Intn(100) + 1

	// Generate 1-10 speed curve points with unique sorted temps.
	numPoints := rng.Intn(10) + 1
	temps := generateUniqueTemps(rng, numPoints)
	sort.Float64s(temps)

	curve := make([]SpeedPoint, numPoints)
	for i, temp := range temps {
		curve[i] = SpeedPoint{
			Temp:  temp,
			Speed: rng.Intn(101), // 0-100
		}
	}

	return StrategyDef{
		FanSpeedUpdateFrequency: freq,
		MovingAverageInterval:   interval,
		SpeedCurve:              curve,
	}
}

// generateUniqueTemps generates n unique temperature values in range [0, 100]
// rounded to 2 decimal places (multipleOf 0.01).
func generateUniqueTemps(rng *rand.Rand, n int) []float64 {
	seen := make(map[float64]bool, n)
	temps := make([]float64, 0, n)
	for len(temps) < n {
		// Generate a temperature value that's a multiple of 0.01 in [0, 100].
		raw := float64(rng.Intn(10001)) / 100.0 // 0.00 to 100.00
		temp := math.Round(raw*100) / 100
		if !seen[temp] {
			seen[temp] = true
			temps = append(temps, temp)
		}
	}
	return temps
}

// randomStrategyKey generates a valid strategy key matching ^[a-zA-Z0-9_-]+$.
func randomStrategyKey(rng *rand.Rand) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"
	length := rng.Intn(8) + 1 // 1-8 characters
	key := make([]byte, length)
	for i := range key {
		key[i] = chars[rng.Intn(len(chars))]
	}
	return string(key)
}

// randomAlphaChar returns a random lowercase letter.
func randomAlphaChar(rng *rand.Rand) string {
	return string(rune('a' + rng.Intn(26))) // #nosec G115 -- bounded to 'a'..'z', cannot overflow rune
}
