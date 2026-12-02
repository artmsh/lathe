// cmd/list.go
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/devenjarvis/lathe/internal/config"
	"github.com/devenjarvis/lathe/internal/store"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all stored tutorials",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := config.TutorialsDir()
		if err != nil {
			return err
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		var table *tabwriter.Writer
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			tut, err := store.ReadMetadata(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			if table == nil {
				table = tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
				_, _ = fmt.Fprintln(table, "SLUG\tTITLE\tSTATUS\tPARTS")
			}
			parts := "single"
			switch {
			case tut.IsSeries():
				parts = fmt.Sprintf("%d parts", len(tut.Parts))
			case tut.Status == store.StatusWriting && len(tut.Parts) == 0:
				parts = "-" // a reservation: the hosted agent is writing part 1
			}
			badge := statusBadge(tut.Status)
			_, _ = fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", tut.Slug, tut.Title, badge, parts)
		}
		if table == nil {
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No tutorials yet. Run /lathe in your coding agent to generate one.")
			return nil
		}
		return table.Flush()
	},
}

func statusBadge(s store.Status) string {
	switch s {
	case store.StatusUnverified:
		return "" // calm default — no badge, matching the web UI
	case store.StatusVerified:
		return "✅ verified"
	case store.StatusVerifying:
		return "⏳ verifying"
	case store.StatusFailed:
		return "❌ failed"
	case store.StatusSkipped:
		return "⚠️ skipped"
	case store.StatusExtending:
		return "⏳ extending"
	case store.StatusStale:
		return "🕰️ stale"
	case store.StatusWriting:
		return "⏳ writing"
	default:
		return string(s)
	}
}

func init() {
	rootCmd.AddCommand(listCmd)
}
