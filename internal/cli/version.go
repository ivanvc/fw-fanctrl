package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is the fw-fanctrl version, injected at build time via -ldflags
// (see .goreleaser.yml and the Makefile). Defaults to "dev" for unversioned builds.
var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the fw-fanctrl version",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println(Version)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
