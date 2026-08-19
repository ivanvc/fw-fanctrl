package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ivanvc/fw-fanctrl/internal/resources"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// printer is used for localized error messages from the jsonschema library.
var printer = message.NewPrinter(language.English)

// ValidateSchema validates the raw JSON configuration against the embedded JSON schema.
// It uses JSON Schema Draft 2020-12 validation and returns descriptive error messages
// on failure.
func ValidateSchema(raw []byte) error {
	// Unmarshal the schema from the embedded resource.
	var schemaDoc any
	if err := json.Unmarshal(resources.ConfigSchema, &schemaDoc); err != nil {
		return fmt.Errorf("parsing embedded schema: %w", err)
	}

	// Unmarshal the instance (config) to validate.
	var instance any
	if err := json.Unmarshal(raw, &instance); err != nil {
		return fmt.Errorf("parsing configuration for schema validation: %w", err)
	}

	// Compile the schema.
	c := jsonschema.NewCompiler()
	if err := c.AddResource("config.schema.json", schemaDoc); err != nil {
		return fmt.Errorf("adding schema resource: %w", err)
	}

	schema, err := c.Compile("config.schema.json")
	if err != nil {
		return fmt.Errorf("compiling JSON schema: %w", err)
	}

	// Validate the instance against the schema.
	if err := schema.Validate(instance); err != nil {
		return fmt.Errorf("schema validation failed: %s", formatValidationError(err))
	}

	return nil
}

// ValidateStrategyReferences checks that defaultStrategy and strategyOnDischarging
// (if non-empty) reference existing keys in the strategies map. It returns descriptive
// error messages on failure.
func ValidateStrategyReferences(data *ConfigData) error {
	if len(data.Strategies) == 0 {
		return errors.New("configuration must contain at least one strategy")
	}

	if _, ok := data.Strategies[data.DefaultStrategy]; !ok {
		return fmt.Errorf("default strategy %q is not a valid strategy; "+
			"it must reference one of the defined strategies: %s",
			data.DefaultStrategy, strategyKeyList(data.Strategies))
	}

	if data.StrategyOnDischarging != "" {
		if _, ok := data.Strategies[data.StrategyOnDischarging]; !ok {
			return fmt.Errorf("discharging strategy %q is not a valid strategy; "+
				"it must reference one of the defined strategies: %s",
				data.StrategyOnDischarging, strategyKeyList(data.Strategies))
		}
	}

	return nil
}

// strategyKeyList returns a comma-separated list of strategy names from the map.
func strategyKeyList(strategies map[string]StrategyDef) string {
	keys := make([]string, 0, len(strategies))
	for k := range strategies {
		keys = append(keys, k)
	}
	return strings.Join(keys, ", ")
}

// formatValidationError produces a human-readable description of a validation error.
func formatValidationError(err error) string {
	var validationErr *jsonschema.ValidationError
	if !errors.As(err, &validationErr) {
		return err.Error()
	}

	// Collect leaf-level errors for a concise summary.
	var messages []string
	collectErrors(validationErr, &messages)

	if len(messages) == 0 {
		return validationErr.Error()
	}

	return strings.Join(messages, "; ")
}

// collectErrors recursively collects leaf error messages from the validation error tree.
func collectErrors(ve *jsonschema.ValidationError, messages *[]string) {
	if len(ve.Causes) == 0 {
		// Leaf error — include the instance location and the error kind's description.
		loc := "/" + strings.Join(ve.InstanceLocation, "/")
		msg := ve.ErrorKind.LocalizedString(printer)
		*messages = append(*messages, fmt.Sprintf("%s: %s", loc, msg))
		return
	}

	for _, cause := range ve.Causes {
		collectErrors(cause, messages)
	}
}
