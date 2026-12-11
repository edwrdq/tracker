package main

import (
	"context"
	"fmt"
	"os"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/edwrdq/tracker/internal/store"
	"github.com/spf13/cobra"
)

var lsOffline bool

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List saved packages",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Load()
		if err != nil {
			return err
		}
		if len(s.Packages) == 0 {
			fmt.Println("no packages yet — try: track add <number> --name <name>")
			return nil
		}

		if !lsOffline {
			client, err := newClient()
			if err != nil {
				return err
			}

			var wg sync.WaitGroup
			for i := range s.Packages {
				wg.Add(1)
				go func(p *store.Package) {
					defer wg.Done()
					t, err := client.Track(context.Background(), p.Number)
					if err != nil {
						return
					}
					p.LastStatus = t.Shipment.StatusMilestone
					p.UpdatedAt = time.Now()
				}(&s.Packages[i])
			}
			wg.Wait()

			if err := s.Save(); err != nil {
				return err
			}
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "NAME\tSTATUS\tNUMBER\tUPDATED")
		for _, p := range s.Packages {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
				p.Name, p.LastStatus, p.Number, p.UpdatedAt.Format("Jan 02 15:04"))
		}
		return w.Flush()
	},
}

func init() {
	lsCmd.Flags().BoolVar(&lsOffline, "offline", false, "show saved data without refreshing")
	rootCmd.AddCommand(lsCmd)
}
