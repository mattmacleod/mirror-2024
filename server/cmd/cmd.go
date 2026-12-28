package cmd

import (
	"log/slog"
	"os"

	"github.com/mattmacleod/mirror-2024/config"
	"github.com/spf13/cobra"
)

// The init function hooks up the cobra command system to start by initialising
// the logging system and the configuration package.
func init() {
	cobra.OnInitialize(initLogging, config.LoadConfigsFromEnv)
}

// Execute adds all child commands to the root and sets flags appropriately.
func Execute() {
	if err := RootCmd.Execute(); err != nil {
		slog.Error("failed to launch", "error", err)
		os.Exit(1)
	}
}

// The initLogging function initializes the logging system, which is the first
// thing that is done before anything else.
func initLogging() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: config.LogLevel(),
	})))
}
