package cli

import "github.com/spf13/cobra"

var pauseCmd = &cobra.Command{
	Use:   "pause",
	Short: "Pause fan control and restore automatic fan management",
	Args:  cobra.NoArgs,
	RunE:  runClientCmd,
}

func init() {
	rootCmd.AddCommand(pauseCmd)
}
