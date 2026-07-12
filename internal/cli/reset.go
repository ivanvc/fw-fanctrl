package cli

import "github.com/spf13/cobra"

var resetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Clear strategy override and return to default",
	Args:  cobra.NoArgs,
	RunE:  runClientCmd,
}

func init() {
	rootCmd.AddCommand(resetCmd)
}
