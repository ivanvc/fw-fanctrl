package cli

import "github.com/spf13/cobra"

var setConfigCmd = &cobra.Command{
	Use:   "set_config <json>",
	Short: "Replace configuration with provided JSON",
	Args:  cobra.ExactArgs(1),
	RunE:  runClientCmd,
}

func init() {
	rootCmd.AddCommand(setConfigCmd)
}
