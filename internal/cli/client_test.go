package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivanvc/fw-fanctrl/internal/output"
	"github.com/ivanvc/fw-fanctrl/internal/socket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuoteArg(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "empty string", input: "", expected: `""`},
		{name: "plain word needs no quoting", input: "aggressive", expected: "aggressive"},
		{name: "contains space", input: "hello world", expected: `"hello world"`},
		{name: "contains single quote", input: "it's cold", expected: `"it's cold"`},
		{name: "contains double quote", input: `say "hi"`, expected: `"say \"hi\""`},
		{name: "contains backslash", input: `back\slash`, expected: `"back\\slash"`},
		{name: "contains tab", input: "a\tb", expected: "\"a\tb\""},
		{name: "contains newline", input: "a\nb", expected: "\"a\nb\""},
		{
			name:     "JSON payload with spaces and quotes",
			input:    `{"defaultStrategy": "eco", "strategyOnDischarging": ""}`,
			expected: `"{\"defaultStrategy\": \"eco\", \"strategyOnDischarging\": \"\"}"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, quoteArg(tc.input))
		})
	}
}

// buildWireCommand replicates the exact command-assembly logic in runClientCmd
// (output-format flag + command name + quoted args), so tests can exercise it
// against a real socket server without depending on the hardcoded
// socket.DefaultSocketPath used in production.
func buildWireCommand(outputFmtStr, cmdName string, args []string) string {
	parts := append([]string{"--output-format", outputFmtStr, cmdName}, args...)
	for i, p := range parts {
		parts[i] = quoteArg(p)
	}
	return strings.Join(parts, " ")
}

// TestQuoteArgRoundTripThroughSocket sends arguments that previously broke set_config
// (JSON containing spaces, embedded double quotes, and a backslash) through a real
// socket.Server, verifying the daemon's shell tokenizer reconstructs the exact
// original argument now that runClientCmd quotes it before sending.
func TestQuoteArgRoundTripThroughSocket(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "JSON with spaces and nested quotes",
			args: []string{`{"defaultStrategy": "eco", "strategyOnDischarging": ""}`},
		},
		{
			name: "value with embedded single quote",
			args: []string{"it's a strategy"},
		},
		{
			name: "value with backslash",
			args: []string{`C:\fans\config.json`},
		},
		{
			name: "multiple args with spaces",
			args: []string{"first arg", "second arg"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotCommand string
			var gotArgs []string
			handler := func(command string, args []string) output.Result {
				gotCommand = command
				gotArgs = args
				return &output.StrategyChangeResult{StrategyName: "ok", IsDefault: false}
			}

			socketPath := filepath.Join(t.TempDir(), "test.sock")
			server := socket.NewServer(socketPath, handler, output.FormatNatural)
			require.NoError(t, server.Start())
			t.Cleanup(func() { _ = server.Stop() })

			client := socket.NewClient(socketPath)
			command := buildWireCommand("NATURAL", "set_config", tc.args)

			resp, err := client.Send(command)
			require.NoError(t, err)
			assert.Contains(t, resp, "Strategy in use: 'ok'")

			assert.Equal(t, "set_config", gotCommand)
			assert.Equal(t, tc.args, gotArgs, "daemon should receive the exact original arguments, unmangled")
		})
	}
}
