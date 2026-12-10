package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <tracking-number>",
	Short: "Adds/saves packages to list",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("todo")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
