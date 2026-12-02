package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devenjarvis/lathe/internal/store"
)

func TestStatusBadge(t *testing.T) {
	tests := []struct {
		status store.Status
		want   string
	}{
		{store.StatusUnverified, ""}, // calm default — no badge, matching the web UI
		{store.StatusVerified, "verified"},
		{store.StatusVerifying, "verifying"},
		{store.StatusFailed, "failed"},
		{store.StatusSkipped, "skipped"},
		{store.StatusExtending, "extending"},
		{store.StatusStale, "stale"},
	}
	for _, tt := range tests {
		got := statusBadge(tt.status)
		if tt.want == "" {
			if got != "" {
				t.Errorf("statusBadge(%q) = %q, want empty", tt.status, got)
			}
			continue
		}
		if !strings.Contains(got, tt.want) {
			t.Errorf("statusBadge(%q) = %q, want it to contain %q", tt.status, got, tt.want)
		}
	}
}

func TestStatusBadgeWriting(t *testing.T) {
	if got := statusBadge(store.StatusWriting); got != "⏳ writing" {
		t.Errorf("statusBadge(writing) = %q", got)
	}
}

func TestListEmptyLibraryWithSidecars(t *testing.T) {
	library := t.TempDir()
	t.Setenv("LATHE_TUTORIALS_DIR", library)
	if err := os.WriteFile(filepath.Join(library, ".lathe-shelves.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := *listCmd
	var output bytes.Buffer
	cmd.SetOut(&output)
	if err := cmd.RunE(&cmd, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(output.String(), "No tutorials yet.") {
		t.Errorf("list output = %q, want the empty-library message", output.String())
	}
}
