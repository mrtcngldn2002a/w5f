package listen

import (
	"context"
	"os"
	"testing"
	"time"

	"w5f/internal/fetch"
)

// TestMpvLive plays a real chapter and a real episode through the mpv of
// this computer, without a sound (W5F_LIVE=mpv).
func TestMpvLive(t *testing.T) {
	if os.Getenv("W5F_LIVE") != "mpv" {
		t.Skip("set W5F_LIVE=mpv to play through the real mpv")
	}
	db := testDB(t)
	_ = db.Set(volumeKey, "0")
	p := &Player{launch: startMpv, way: resolve}
	p.Open()
	defer p.Stop()
	t.Logf("device %q", audioDevice())
	wait := func(what string, most time.Duration, ok func(State) bool) {
		t.Helper()
		start := time.Now()
		for time.Since(start) < most {
			if s := p.State(); ok(s) {
				t.Logf("%s after %.1f s: %s", what, time.Since(start).Seconds(), Clock(int(s.Pos)))
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatalf("never %s: %+v", what, p.State())
	}
	b, err := LibriVox(context.Background(), fetch.New(t.TempDir(), "test"), 271)
	if err != nil {
		t.Fatal(err)
	}
	prog := Program{Key: "b", Title: b.Title, Tracks: b.Tracks()}
	if err := p.Play(db, prog, 0, 600); err != nil {
		t.Fatal(err)
	}
	wait("the book plays from 10:00", 40*time.Second, func(s State) bool { return !s.Opening && s.Pos > 601.5 && s.Pos < 640 && s.Dur > 2000 })
	p.Toggle()
	at, _ := p.k.float("time-pos")
	time.Sleep(1500 * time.Millisecond)
	if now, _ := p.k.float("time-pos"); now-at > 0.3 {
		t.Errorf("it plays on while paused: %.1f → %.1f", at, now)
	}
	p.Toggle()
	p.Skip(15)
	wait("15 seconds on", 20*time.Second, func(s State) bool { return s.Pos > at+15 })
	// To the end of the chapter: the next one follows of itself.
	p.Skip(p.State().Dur - p.State().Pos - 3)
	wait("chapter 2", 40*time.Second, func(s State) bool { return s.N == 1 && !s.Opening && s.Pos > 1 })
	s := SeriesByKey("suspense") // file names with spaces and brackets
	if err := p.Play(db, Program{Key: "r", Title: "r", Tracks: []Track{s.Track(0)}}, 0, 0); err != nil {
		t.Fatal(err)
	}
	wait("the radio play", 40*time.Second, func(s State) bool { return s.Program.Key == "r" && s.Pos > 1 })
	if m, ok := MarkOf(db, "b"); !ok || m.N != 1 {
		t.Errorf("the book's place: %+v", m)
	}
	k := p.k
	p.Stop()
	select {
	case <-k.done:
	case <-time.After(3 * time.Second):
		t.Error("mpv is still there")
	}
}
