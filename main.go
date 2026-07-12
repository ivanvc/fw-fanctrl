package main

import (
	"os"

	"github.com/ivanvc/fw-fanctrl/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
