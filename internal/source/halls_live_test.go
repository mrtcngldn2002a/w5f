package source

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"w5f/internal/discover"
	"w5f/internal/doc"
	"w5f/internal/fetch"
	"w5f/internal/store"
)

// TestHallsLive opens every subject of the Open Shelves and a random page of
// every one of its sources, from the real sites (W5F_LIVE=1).
func TestHallsLive(t *testing.T) {
	if os.Getenv("W5F_LIVE") == "" {
		t.Skip("set W5F_LIVE=1 to try the real sites")
	}
	old := Fetcher
	Fetcher = fetch.New(t.TempDir(), "test")
	t.Cleanup(func() { Fetcher = old })
	db, err := store.Open(filepath.Join(t.TempDir(), "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store.SetDefault(db)
	open := func(t *testing.T, target string) *doc.Document {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		start := time.Now()
		d, err := Load(ctx, target, Options{})
		if err != nil {
			t.Errorf("%s: %v", target, err)
			return nil
		}
		t.Logf("%.1fs %s", time.Since(start).Seconds(), d.Title)
		return d
	}
	t.Run("all", func(t *testing.T) {
		for _, key := range discover.HallKeys() {
			t.Run("subject "+key, func(t *testing.T) {
				t.Parallel()
				d := open(t, "w5f:halls/"+key)
				if d == nil {
					return
				}
				for _, b := range d.Blocks {
					if p, ok := b.(doc.Paragraph); ok && len(p.Text) > 0 && strings.HasPrefix(p.Text[0].Text, "No answer") {
						t.Error(p.Text[0].Text)
					}
				}
				t.Logf("%d links", len(d.Links))
			})
		}
		for name, target := range discover.HallSources() {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				open(t, target)
			})
		}
	})
}
