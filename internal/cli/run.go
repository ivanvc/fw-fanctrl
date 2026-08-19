package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ivanvc/fw-fanctrl/internal/config"
	"github.com/ivanvc/fw-fanctrl/internal/controller"
	"github.com/ivanvc/fw-fanctrl/internal/hardware"
	"github.com/ivanvc/fw-fanctrl/internal/output"
	"github.com/ivanvc/fw-fanctrl/internal/socket"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var runCmd = &cobra.Command{
	Use:   "run [strategy]",
	Short: "Start the fan control daemon",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runDaemon,
}

func init() {
	runCmd.Flags().String("config", "", "Path to configuration file")
	runCmd.Flags().Bool("silent", false, "Suppress status output")
	runCmd.Flags().String("hardware-controller", "framework_tool", "Hardware controller backend")
	_ = viper.BindPFlag("config", runCmd.Flags().Lookup("config"))
	_ = viper.BindPFlag("silent", runCmd.Flags().Lookup("silent"))
	_ = viper.BindPFlag("hardware-controller", runCmd.Flags().Lookup("hardware-controller"))
	rootCmd.AddCommand(runCmd)
}

func runDaemon(cmd *cobra.Command, args []string) error {
	// Parse output format.
	outputFormat, err := parseOutputFormat(viper.GetString("output-format"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", output.FormatResult(&output.ErrorResult{Reason: err.Error()}, outputFormat))
		os.Exit(1)
	}

	// Resolve config path.
	configFlag := viper.GetString("config")
	configPath, err := config.ResolvePath(configFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", output.FormatResult(&output.ErrorResult{Reason: fmt.Sprintf("failed to resolve config path: %s", err.Error())}, outputFormat))
		os.Exit(1)
	}

	// Load configuration.
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", output.FormatResult(&output.ErrorResult{Reason: fmt.Sprintf("failed to load configuration: %s", err.Error())}, outputFormat))
		os.Exit(1)
	}

	// Create hardware controller.
	hwController := viper.GetString("hardware-controller")
	var hw hardware.HardwareController
	switch hwController {
	case "framework_tool":
		hw = hardware.NewFrameworkToolController()
	default:
		fmt.Fprintf(os.Stderr, "%s\n", output.FormatResult(&output.ErrorResult{Reason: fmt.Sprintf("unsupported hardware controller: %s", hwController)}, outputFormat))
		os.Exit(1)
	}

	// Create fan controller.
	fc := controller.New(hw, cfg, outputFormat)

	// If a positional strategy argument was provided, apply it.
	if len(args) > 0 {
		strategy := args[0]
		result := fc.HandleCommand("use", []string{strategy})
		if _, isErr := result.(*output.ErrorResult); isErr {
			fmt.Fprintf(os.Stderr, "%s\n", output.FormatResult(result, outputFormat))
			os.Exit(1)
		}
	}

	// Create context with cancel for clean shutdown.
	ctx, cancel := context.WithCancel(context.Background())

	// Start socket server.
	socketPath := socket.DefaultSocketPath
	srv := socket.NewServer(socketPath, fc.HandleCommand, outputFormat)
	if err := srv.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", output.FormatResult(&output.ErrorResult{Reason: fmt.Sprintf("failed to start socket server: %s", err.Error())}, outputFormat))
		_ = hw.RestoreAutoFan()
		os.Exit(1)
	}
	// Every exit path below terminates via os.Exit, which skips deferred calls,
	// so srv.Stop() is called explicitly on each path instead of via defer.

	// Set up signal handler.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigCh
		_ = hw.RestoreAutoFan()
		cancel()
	}()

	// Run the fan control loop.
	silent := viper.GetBool("silent")
	if err := fc.Run(ctx, silent); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", output.FormatResult(&output.ErrorResult{Reason: err.Error()}, outputFormat))
		_ = hw.RestoreAutoFan()
		_ = srv.Stop()
		os.Exit(1)
	}

	_ = srv.Stop()
	os.Exit(0)
	return nil // unreachable, but satisfies the RunE signature
}
