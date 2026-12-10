package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List saved packages",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("todo")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(lsCmd)
}
