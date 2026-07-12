package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/ivanvc/fw-fanctrl/internal/output"
	"github.com/ivanvc/fw-fanctrl/internal/socket"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// runClientCmd is the shared RunE function for all client subcommands.
// It builds the command string from the subcommand name and its arguments,
// sends it to the daemon via the Unix socket, and prints the response.
func runClientCmd(cmd *cobra.Command, args []string) error {
	// Include the output format in the command so the daemon knows how to format the response.
	outputFmtStr := viper.GetString("output-format")
	parts := append([]string{"--output-format", outputFmtStr, cmd.Name()}, args...)
	command := strings.Join(parts, " ")

	socketPath := socket.DefaultSocketPath
	client := socket.NewClient(socketPath)

	response, err := client.Send(command)
	if err != nil {
		outputFmt, _ := parseOutputFormat(viper.GetString("output-format"))
		errResult := &output.ErrorResult{Reason: err.Error()}
		fmt.Fprintln(os.Stdout, output.FormatResult(errResult, outputFmt))
		os.Exit(1)
	}

	fmt.Print(response)
	if len(response) > 0 && response[len(response)-1] != '\n' {
		fmt.Println()
	}
	return nil
}
