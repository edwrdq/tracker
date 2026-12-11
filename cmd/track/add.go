package main

import (
	"context"
	"fmt"
	"time"

	"github.com/edwrdq/tracker/internal/store"
	"github.com/edwrdq/tracker/ship24"
	"github.com/spf13/cobra"
)

var addName string

var addCmd = &cobra.Command{
	Use:   "add <tracking-number>",
	Short: "Adds/saves packages to list",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		number := ship24.Normalize(args[0])
		if err := ship24.Validate(number); err != nil {
			return err
		}

		name := addName
		if name == "" {
			name = number
		}

		s, err := store.Load()
		if err != nil {
			return err
		}
		now := time.Now()
		if err := s.Add(store.Package{
			Name:    name,
			Number:  number,
			AddedAt: now,
		}); err != nil {
			return err
		}

		client, err := newClient()
		if err != nil {
			return err
		}
		t, err := client.Track(context.Background(), number)
		if err != nil {
			return err
		}

		p := &s.Packages[len(s.Packages)-1]
		p.LastStatus = t.Shipment.StatusMilestone
		p.UpdatedAt = time.Now()

		if err := s.Save(); err != nil {
			return err
		}

		fmt.Printf("📦 added %q (%s)\n", name, p.LastStatus)
		return nil
	},
}

func init() {
	addCmd.Flags().StringVarP(&addName, "name", "n", "", "nickname for the package")
	rootCmd.AddCommand(addCmd)
}
