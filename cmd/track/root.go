package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/edwrdq/tracker/ship24"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:           "Track",
	Short:         "Track packages from your terminal",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newClient() (*ship24.Client, error) {
	key := os.Getenv("SHIP24_API_KEY")
	if key == "" {
		return nil, errors.New("SHIP24_API_KEY not set (get a free key at ship24.com)")
	}
	return ship24.NewClient(key), nil
}
