package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// SpeedPoint defines a single temperature-speed pair on the fan curve.
type SpeedPoint struct {
	Temp  float64 `json:"temp"`
	Speed int     `json:"speed"`
}

// StrategyDef defines a fan control strategy as stored in configuration.
type StrategyDef struct {
	FanSpeedUpdateFrequency int          `json:"fanSpeedUpdateFrequency,omitempty"`
	MovingAverageInterval   int          `json:"movingAverageInterval,omitempty"`
	SpeedCurve              []SpeedPoint `json:"speedCurve"`
}

// ConfigData represents the top-level configuration JSON structure.
type ConfigData struct {
	Schema                string                 `json:"$schema"`
	DefaultStrategy       string                 `json:"defaultStrategy"`
	StrategyOnDischarging string                 `json:"strategyOnDischarging"`
	Strategies            map[string]StrategyDef `json:"strategies"`
}

// Configuration holds a loaded and validated configuration along with its file path.
type Configuration struct {
	Path string
	Data *ConfigData
}

// DefaultSchemaValue is the $schema value injected when the field is missing.
const DefaultSchemaValue = "./config.schema.json"

// Load reads, parses, and validates a configuration file at the given path.
func Load(path string) (*Configuration, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading configuration file: %w", err)
	}

	data, err := parseAndValidate(raw)
	if err != nil {
		return nil, err
	}

	return &Configuration{Path: path, Data: data}, nil
}

// Reload re-reads the configuration from the same path used at load time.
func (c *Configuration) Reload() error {
	raw, err := os.ReadFile(c.Path)
	if err != nil {
		return fmt.Errorf("reading configuration file: %w", err)
	}

	data, err := parseAndValidate(raw)
	if err != nil {
		return err
	}

	c.Data = data
	return nil
}

// Replace validates the provided raw JSON and replaces the in-memory configuration.
func (c *Configuration) Replace(rawJSON string) error {
	data, err := parseAndValidate([]byte(rawJSON))
	if err != nil {
		return err
	}

	c.Data = data
	return nil
}

// Save persists the current in-memory configuration to disk at the configured path.
func (c *Configuration) Save() error {
	raw, err := json.MarshalIndent(c.Data, "", "    ")
	if err != nil {
		return fmt.Errorf("marshaling configuration: %w", err)
	}

	if err := os.WriteFile(c.Path, raw, 0600); err != nil {
		return fmt.Errorf("writing configuration file: %w", err)
	}

	return nil
}

// GetStrategy returns the StrategyDef for the given strategy name.
func (c *Configuration) GetStrategy(name string) (*StrategyDef, error) {
	strat, ok := c.Data.Strategies[name]
	if !ok {
		return nil, fmt.Errorf("strategy %q not found in configuration", name)
	}
	return &strat, nil
}

// GetDefaultStrategy returns the StrategyDef referenced by defaultStrategy.
func (c *Configuration) GetDefaultStrategy() (*StrategyDef, error) {
	return c.GetStrategy(c.Data.DefaultStrategy)
}

// GetDischargingStrategy returns the StrategyDef referenced by strategyOnDischarging.
// If strategyOnDischarging is empty, it falls back to the default strategy.
func (c *Configuration) GetDischargingStrategy() (*StrategyDef, error) {
	name := c.Data.StrategyOnDischarging
	if name == "" {
		return c.GetDefaultStrategy()
	}
	return c.GetStrategy(name)
}

// StrategyNames returns a sorted list of all strategy names in the configuration.
func (c *Configuration) StrategyNames() []string {
	names := make([]string, 0, len(c.Data.Strategies))
	for name := range c.Data.Strategies {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// parseAndValidate parses raw JSON into ConfigData, injects $schema if missing,
// and validates strategy references.
func parseAndValidate(raw []byte) (*ConfigData, error) {
	// First parse into a generic map to inject $schema if missing.
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(raw, &rawMap); err != nil {
		return nil, fmt.Errorf("parsing configuration: %w", err)
	}

	if _, ok := rawMap["$schema"]; !ok {
		schemaVal, _ := json.Marshal(DefaultSchemaValue)
		rawMap["$schema"] = schemaVal
	}

	// Re-marshal with the injected schema and parse into the typed struct.
	modified, err := json.Marshal(rawMap)
	if err != nil {
		return nil, fmt.Errorf("re-encoding configuration: %w", err)
	}

	var data ConfigData
	if err := json.Unmarshal(modified, &data); err != nil {
		return nil, fmt.Errorf("parsing configuration: %w", err)
	}

	// Validate via JSON Schema (Draft 2020-12).
	if err := ValidateSchema(modified); err != nil {
		return nil, err
	}

	// Validate strategy references (semantic cross-field check).
	if err := ValidateStrategyReferences(&data); err != nil {
		return nil, err
	}

	return &data, nil
}
