package socket

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/ivanvc/fw-fanctrl/internal/output"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestHandler creates a mock handler that echoes the command and args joined
// by underscores as a StrategyChangeResult.
func newTestHandler() CommandHandler {
	return func(command string, args []string) output.Result {
		return &output.StrategyChangeResult{
			StrategyName: command + "_" + strings.Join(args, "_"),
			IsDefault:    false,
		}
	}
}

// setupTestServer creates a server with a temp socket path and the given handler,
// starts it, and returns the server and socket path. It registers cleanup to stop
// the server after the test.
func setupTestServer(t *testing.T, handler CommandHandler) (*Server, string) {
	t.Helper()

	socketPath := filepath.Join(t.TempDir(), "test.sock")
	server := NewServer(socketPath, handler, output.FormatNatural)

	err := server.Start()
	require.NoError(t, err, "server should start without error")

	t.Cleanup(func() {
		_ = server.Stop()
	})

	return server, socketPath
}

func TestConnectionLifecycle(t *testing.T) {
	t.Parallel()

	_, socketPath := setupTestServer(t, newTestHandler())

	client := NewClient(socketPath)
	resp, err := client.Send("use lazy")

	require.NoError(t, err)
	assert.Contains(t, resp, "use_lazy")
	assert.Contains(t, resp, "Strategy in use: 'use_lazy'")
}

func TestMalformedInput(t *testing.T) {
	t.Parallel()

	_, socketPath := setupTestServer(t, newTestHandler())

	client := NewClient(socketPath)

	// Send empty string - server should respond with error about reading/parsing.
	resp, err := client.Send("")
	require.NoError(t, err)
	assert.Contains(t, resp, "[Error]")
}

func TestCompleteResponse(t *testing.T) {
	t.Parallel()

	_, socketPath := setupTestServer(t, newTestHandler())

	client := NewClient(socketPath)
	resp, err := client.Send("print all status")

	require.NoError(t, err)
	// The handler joins command + args, so we expect "print_all_status"
	assert.Contains(t, resp, "print_all_status")
	assert.Contains(t, resp, "Strategy in use: 'print_all_status'")
	assert.Contains(t, resp, "Default: false")
}

func TestSequentialConnections(t *testing.T) {
	t.Parallel()

	_, socketPath := setupTestServer(t, newTestHandler())

	client := NewClient(socketPath)

	// Send multiple sequential commands and verify each gets the correct response.
	commands := []string{"use alpha", "use beta", "reset", "print speed"}
	expected := []string{"use_alpha", "use_beta", "reset_", "print_speed"}

	for i, cmd := range commands {
		resp, err := client.Send(cmd)
		require.NoError(t, err, "command %d (%s) should not error", i, cmd)
		assert.Contains(t, resp, expected[i],
			"command %d (%s) should contain expected substring", i, cmd)
	}
}

func TestShellTokenization(t *testing.T) {
	t.Parallel()

	// Use a handler that returns the raw args so we can verify tokenization.
	handler := func(command string, args []string) output.Result {
		return &output.StrategyChangeResult{
			StrategyName: command + "|" + strings.Join(args, "|"),
			IsDefault:    false,
		}
	}

	_, socketPath := setupTestServer(t, handler)

	client := NewClient(socketPath)

	// Send a command with single-quoted JSON argument.
	resp, err := client.Send(`set_config '{"key":"value"}'`)
	require.NoError(t, err)
	// Should tokenize into command="set_config", args=[`{"key":"value"}`]
	assert.Contains(t, resp, `set_config|{"key":"value"}`)
}

// TestLargePayloadNotTruncated verifies that a command argument larger than the
// old single-Read 4096-byte buffer is received in full rather than truncated.
// Regression test for handleConnection previously doing one conn.Read(buf) call
// instead of reading until the client closes its write side.
func TestLargePayloadNotTruncated(t *testing.T) {
	t.Parallel()

	handler := func(command string, args []string) output.Result {
		return &output.StrategyChangeResult{
			StrategyName: command + ":" + strings.Join(args, ""),
			IsDefault:    false,
		}
	}

	_, socketPath := setupTestServer(t, handler)
	client := NewClient(socketPath)

	// Well over the old 4096-byte single-Read buffer that used to truncate large commands.
	bigArg := strings.Repeat("X", 200000)
	resp, err := client.Send("use '" + bigArg + "'")

	require.NoError(t, err)
	assert.Contains(t, resp, bigArg, "large argument should survive the full round trip without truncation")
}

func TestSequentialConnectionsConcurrent(t *testing.T) {
	t.Parallel()

	_, socketPath := setupTestServer(t, newTestHandler())

	// Launch multiple goroutines that send commands. Since the server handles one
	// connection at a time, they will queue on the backlog. Each should still get
	// the correct response.
	const numClients = 5
	var wg sync.WaitGroup

	results := make([]string, numClients)
	errors := make([]error, numClients)

	for i := range numClients {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			client := NewClient(socketPath)
			cmd := fmt.Sprintf("use strategy%d", idx)
			resp, err := client.Send(cmd)
			results[idx] = resp
			errors[idx] = err
		}(i)
	}

	wg.Wait()

	for i := range numClients {
		require.NoError(t, errors[i], "client %d should not error", i)
		expected := fmt.Sprintf("use_strategy%d", i)
		assert.Contains(t, results[i], expected,
			"client %d should get correct response", i)
	}
}
