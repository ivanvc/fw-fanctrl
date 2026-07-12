package cli

import "github.com/spf13/cobra"

var resumeCmd = &cobra.Command{
	Use:   "resume",
	Short: "Resume fan control",
	Args:  cobra.NoArgs,
	RunE:  runClientCmd,
}

func init() {
	rootCmd.AddCommand(resumeCmd)
}
