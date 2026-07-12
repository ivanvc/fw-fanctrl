package cli

import "github.com/spf13/cobra"

var printCmd = &cobra.Command{
	Use:   "print [selection]",
	Short: "Print current status or specific information",
	Long: `Print current status or specific information.

Available selections:
  all      Full status: strategy, speed, temperatures, active state (default)
  active   Whether the daemon is actively controlling the fan
  current  The name of the current strategy in use
  list     List all available strategy names
  speed    The current fan speed percentage`,
	Args:      cobra.MaximumNArgs(1),
	ValidArgs: []string{"all", "active", "current", "list", "speed"},
	RunE:      runPrintCmd,
}

func init() {
	rootCmd.AddCommand(printCmd)
}

// runPrintCmd defaults the selection to "all" if not provided, then delegates
// to the shared client command logic.
func runPrintCmd(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		args = []string{"all"}
	}
	return runClientCmd(cmd, args)
}
