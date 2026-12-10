package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/edwrdq/tracker/ship24"
)

func main() {
	key := os.Getenv("SHIP24_API_KEY")
	if key == "" {
		log.Fatal("SHIP24_API_KEY not set")
	}

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: track <tracking-number>")
		os.Exit(2)
	}
	number := os.Args[1]

	client := ship24.NewClient(key)
	t, err := client.Track(context.Background(), number)
	if err != nil {
		log.Fatal(err)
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
}
