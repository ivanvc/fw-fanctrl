package cli

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "fw-fanctrl",
	Short: "Framework laptop fan control daemon",
	Long: `fw-fanctrl controls fan speed on Framework laptops based on configurable
temperature strategies. Run as a daemon via systemd, and interact with it
using the subcommands below.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	rootCmd.Version = Version
	rootCmd.PersistentFlags().String("output-format", "NATURAL", "Output format: NATURAL or JSON")
	rootCmd.PersistentFlags().String("socket-controller", "unix", "Socket controller type")
	_ = viper.BindPFlag("output-format", rootCmd.PersistentFlags().Lookup("output-format"))
	_ = viper.BindPFlag("socket-controller", rootCmd.PersistentFlags().Lookup("socket-controller"))
}

// Execute runs the root CLI command.
func Execute() error {
	return rootCmd.Execute()
}
