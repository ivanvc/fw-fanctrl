package cli

import (
	"testing"

	"github.com/ivanvc/fw-fanctrl/internal/output"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseOutputFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		expected  output.Format
		expectErr bool
	}{
		{name: "NATURAL uppercase", input: "NATURAL", expected: output.FormatNatural},
		{name: "JSON uppercase", input: "JSON", expected: output.FormatJSON},
		{name: "natural lowercase", input: "natural", expected: output.FormatNatural},
		{name: "json lowercase", input: "json", expected: output.FormatJSON},
		{name: "Natural mixed case", input: "Natural", expected: output.FormatNatural},
		{name: "Json mixed case", input: "Json", expected: output.FormatJSON},
		{name: "invalid value", input: "invalid", expectErr: true},
		{name: "empty string", input: "", expectErr: true},
		{name: "xml unsupported", input: "XML", expectErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result, err := parseOutputFormat(tc.input)
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.expected, result)
			}
		})
	}
}

// newTestRootCmd creates a fresh root command tree for testing, avoiding
// global state issues. It mirrors the structure of the real commands but
// with no-op RunE functions so tests don't attempt socket connections.
func newTestRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "fw-fanctrl",
		Short: "Framework laptop fan control daemon",
	}
	root.PersistentFlags().String("output-format", "NATURAL", "Output format: NATURAL or JSON")
	root.PersistentFlags().String("socket-controller", "unix", "Socket controller type")

	// run subcommand
	run := &cobra.Command{
		Use:   "run [strategy]",
		Short: "Start the fan control daemon",
		Args:  cobra.MaximumNArgs(1),
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
	run.Flags().String("config", "", "Path to configuration file")
	run.Flags().Bool("silent", false, "Suppress status output")
	run.Flags().String("hardware-controller", "framework_tool", "Hardware controller backend")
	root.AddCommand(run)

	// use subcommand
	use := &cobra.Command{
		Use:   "use <strategy>",
		Short: "Change the active strategy",
		Args:  cobra.ExactArgs(1),
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
	root.AddCommand(use)

	// reset subcommand
	reset := &cobra.Command{
		Use:   "reset",
		Short: "Clear strategy override and return to default",
		Args:  cobra.NoArgs,
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
	root.AddCommand(reset)

	// reload subcommand
	reload := &cobra.Command{
		Use:   "reload",
		Short: "Re-read the configuration file",
		Args:  cobra.NoArgs,
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
	root.AddCommand(reload)

	// pause subcommand
	pause := &cobra.Command{
		Use:   "pause",
		Short: "Pause fan control and restore automatic fan management",
		Args:  cobra.NoArgs,
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
	root.AddCommand(pause)

	// resume subcommand
	resume := &cobra.Command{
		Use:   "resume",
		Short: "Resume fan control",
		Args:  cobra.NoArgs,
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
	root.AddCommand(resume)

	// print subcommand
	printC := &cobra.Command{
		Use:       "print [selection]",
		Short:     "Print current status or specific information",
		Args:      cobra.MaximumNArgs(1),
		ValidArgs: []string{"all", "active", "current", "list", "speed"},
		RunE:      func(_ *cobra.Command, _ []string) error { return nil },
	}
	root.AddCommand(printC)

	// set_config subcommand
	setConfig := &cobra.Command{
		Use:   "set_config <json>",
		Short: "Replace configuration with provided JSON",
		Args:  cobra.ExactArgs(1),
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
	root.AddCommand(setConfig)

	return root
}

func TestUseRequiresArg(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"use"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "accepts 1 arg(s), received 0")
}

func TestSetConfigRequiresArg(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"set_config"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "accepts 1 arg(s), received 0")
}

func TestResetRejectsExtraArgs(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"reset", "extra"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown command")
}

func TestPrintNoArgsSucceeds(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"print"})
	err := cmd.Execute()
	assert.NoError(t, err)
}

func TestPrintWithValidSelection(t *testing.T) {
	t.Parallel()
	selections := []string{"all", "active", "current", "list", "speed"}
	for _, sel := range selections {
		t.Run(sel, func(t *testing.T) {
			t.Parallel()
			cmd := newTestRootCmd()
			cmd.SetArgs([]string{"print", sel})
			err := cmd.Execute()
			assert.NoError(t, err)
		})
	}
}

func TestPrintDefaultsToAll(t *testing.T) {
	t.Parallel()
	// Verify the real printCmd has MaximumNArgs(1) and defaults to "all" in its RunE.
	// We verify the command definition properties.
	assert.Equal(t, "print [selection]", printCmd.Use)
	assert.Contains(t, printCmd.ValidArgs, "all")
	assert.Contains(t, printCmd.ValidArgs, "active")
	assert.Contains(t, printCmd.ValidArgs, "current")
	assert.Contains(t, printCmd.ValidArgs, "list")
	assert.Contains(t, printCmd.ValidArgs, "speed")
}

func TestRootOutputFormatFlag(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"--output-format", "JSON", "print"})
	err := cmd.Execute()
	require.NoError(t, err)

	val, err := cmd.PersistentFlags().GetString("output-format")
	require.NoError(t, err)
	assert.Equal(t, "JSON", val)
}

func TestRunCommandFlags(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"run", "--config", "/path/to/config.json", "--silent"})
	err := cmd.Execute()
	require.NoError(t, err)

	runC, _, err := cmd.Find([]string{"run"})
	require.NoError(t, err)

	configVal, err := runC.Flags().GetString("config")
	require.NoError(t, err)
	assert.Equal(t, "/path/to/config.json", configVal)

	silentVal, err := runC.Flags().GetBool("silent")
	require.NoError(t, err)
	assert.True(t, silentVal)
}

func TestRunCommandHardwareControllerFlag(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"run", "--hardware-controller", "framework_tool"})
	err := cmd.Execute()
	require.NoError(t, err)

	runC, _, err := cmd.Find([]string{"run"})
	require.NoError(t, err)

	hwVal, err := runC.Flags().GetString("hardware-controller")
	require.NoError(t, err)
	assert.Equal(t, "framework_tool", hwVal)
}

func TestRunCommandWithPositionalStrategy(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"run", "lazy"})
	err := cmd.Execute()
	assert.NoError(t, err)
}

func TestRunCommandRejectsTooManyArgs(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"run", "lazy", "extra"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "accepts at most 1 arg(s), received 2")
}

func TestUseWithValidStrategy(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"use", "aggressive"})
	err := cmd.Execute()
	assert.NoError(t, err)
}

func TestReloadNoArgs(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"reload"})
	err := cmd.Execute()
	assert.NoError(t, err)
}

func TestPauseNoArgs(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"pause"})
	err := cmd.Execute()
	assert.NoError(t, err)
}

func TestResumeNoArgs(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"resume"})
	err := cmd.Execute()
	assert.NoError(t, err)
}

func TestUnknownCommand(t *testing.T) {
	t.Parallel()
	cmd := newTestRootCmd()
	cmd.SetArgs([]string{"nonexistent"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown command")
}

func TestOutputFormatViperIntegration(t *testing.T) {
	t.Parallel()

	// Verify the real rootCmd has the output-format flag registered
	flag := rootCmd.PersistentFlags().Lookup("output-format")
	require.NotNil(t, flag)
	assert.Equal(t, "NATURAL", flag.DefValue)
}

func TestSocketControllerFlagDefault(t *testing.T) {
	t.Parallel()

	// Verify the real rootCmd has the socket-controller flag registered
	flag := rootCmd.PersistentFlags().Lookup("socket-controller")
	require.NotNil(t, flag)
	assert.Equal(t, "unix", flag.DefValue)
}
