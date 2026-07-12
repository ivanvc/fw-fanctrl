package cli

import "github.com/spf13/cobra"

var useCmd = &cobra.Command{
	Use:   "use <strategy>",
	Short: "Change the active strategy",
	Long: `Change the active fan control strategy.

Use "fw-fanctrl print list" to see available strategies.`,
	Args: cobra.ExactArgs(1),
	RunE: runClientCmd,
}

func init() {
	rootCmd.AddCommand(useCmd)
}
