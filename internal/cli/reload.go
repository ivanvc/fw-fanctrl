package cli

import "github.com/spf13/cobra"

var reloadCmd = &cobra.Command{
	Use:   "reload",
	Short: "Re-read the configuration file",
	Args:  cobra.NoArgs,
	RunE:  runClientCmd,
}

func init() {
	rootCmd.AddCommand(reloadCmd)
}
