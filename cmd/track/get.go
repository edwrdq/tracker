package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/edwrdq/tracker/ship24"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get <tracking-number>",
	Short: "Look up a package once without saving it",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := os.Getenv("SHIP24_API_KEY")
		if key == "" {
			return errors.New("SHIP24_API_KEY not set")
		}

		client := ship24.NewClient(key)
		t, err := client.Track(context.Background(), args[0])
		if err != nil {
			return err
		}

		fmt.Printf("\n📦 %s\n", t.Tracker.TrackingNumber)
		fmt.Printf("   status:  %s\n", t.Shipment.StatusMilestone)
		if s := t.Shipment.Delivery.Service; s != nil {
			fmt.Printf("   service: %s\n", *s)
		}
		fmt.Println()

		for _, e := range t.Events {
			loc := "-"
			if e.Location != nil {
				loc = *e.Location
			}
			fmt.Printf("   %s  %-45s  %s\n",
				e.Datetime.Format("Jan 02 15:04"),
				e.Status,
				loc,
			)
		}
		fmt.Println()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
