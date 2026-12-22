package listen

import (
	"bufio"
	"encoding/json"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"w5f/internal/store"
)

// fakeMpv answers as mpv does over its IPC.
type fakeMpv struct {
	t     *testing.T
	c     net.Conn
	mu    sync.Mutex
	urls  []string
	start []string
	props map[string]any
	pos   float64
	dur   float64
	entry int
	quit  bool
	slow  bool // it never gets to play
}

func newFake(t *testing.T) (*fakeMpv, *Player) {
	f := &fakeMpv{t: t, props: map[string]any{}, dur: 100}
	p := &Player{launch: func() (*conn, error) {
		a, b := net.Pipe()
		f.mu.Lock()
		f.c, f.quit = b, false
		f.mu.Unlock()
		go f.serve(b)
		return newConn(a), nil
	}}
	p.Open()
	t.Cleanup(func() { p.Stop() })
	return f, p
}

func (f *fakeMpv) say(v any) {
	b, _ := json.Marshal(v)
	f.c.Write(append(b, '\n'))
}

func (f *fakeMpv) serve(c net.Conn) {
	sc := bufio.NewScanner(c)
	for sc.Scan() {
		var r struct {
			Command []any `json:"command"`
			ID      int   `json:"request_id"`
		}
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		ans := map[string]any{"request_id": r.ID, "error": "success"}
		f.mu.Lock()
		loaded := false
		switch r.Command[0] {
		case "set_property":
			f.props[r.Command[1].(string)] = r.Command[2]
			if r.Command[1] == "start" {
				f.start = append(f.start, r.Command[2].(string))
			}
		case "loadfile":
			f.urls = append(f.urls, r.Command[1].(string))
			f.entry++
			f.pos = 0
			ans["data"] = map[string]any{"playlist_entry_id": f.entry}
			loaded = true
		case "get_property":
			ans["data"] = map[string]float64{"time-pos": f.pos, "duration": f.dur}[r.Command[1].(string)]
		case "seek":
			f.pos += r.Command[1].(float64)
		case "quit":
			f.quit = true
		}
		quit, slow := f.quit, f.slow
		f.mu.Unlock()
		f.say(ans)
		if loaded {
			f.say(map[string]any{"event": "property-change", "name": "paused-for-cache", "data": false})
			if !slow {
				f.say(map[string]any{"event": "playback-restart"})
			}
		}
		if quit {
			c.Close()
			return
		}
	}
}

func (f *fakeMpv) at(pos float64) { f.mu.Lock(); f.pos = pos; f.mu.Unlock() }

func (f *fakeMpv) end(why string) {
	f.mu.Lock()
	n := f.entry
	f.mu.Unlock()
	f.say(map[string]any{"event": "end-file", "reason": why, "playlist_entry_id": n})
}

func (f *fakeMpv) loads() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.urls) }

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 500 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("never: " + what)
}

func testDB(t *testing.T) *store.DB {
	db, err := store.Open(filepath.Join(t.TempDir(), "w5f.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

var book = Program{Key: "w5f:halls/listen/book/1", Title: "Book", By: "Someone", Tracks: []Track{
	{Title: "One", URL: "http://x/1.mp3", Secs: 100}, {Title: "Two", URL: "http://x/2.mp3", Secs: 100}}}

func TestPlaysPartAfterPartAndForgetsWhatIsHeard(t *testing.T) {
	f, p := newFake(t)
	db := testDB(t)
	if err := p.Play(db, book, 0, 0); err != nil {
		t.Fatal(err)
	}
	f.at(99)
	until(t, "the position", func() bool { return p.State().Pos == 99 })
	f.end("eof")
	until(t, "the second part", func() bool { return p.State().N == 1 && f.loads() == 2 })
	if f.urls[1] != "http://x/2.mp3" || f.start[1] != "0.0" {
		t.Errorf("%v from %v", f.urls, f.start)
	}
	until(t, "the place in the second part", func() bool { m, ok := MarkOf(db, book.Key); return ok && m.N == 1 })
	f.at(98)
	until(t, "the position", func() bool { return p.State().Pos == 98 })
	f.end("eof")
	until(t, "the end", func() bool { return !p.State().On })
	if ms := Marks(db); len(ms) != 0 {
		t.Errorf("a book heard to its end is still begun: %+v", ms)
	}
	// Another one starts a player of its own.
	if err := p.Play(db, book, 1, 7); err != nil || !p.State().On || p.State().N != 1 {
		t.Errorf("%v %+v", err, p.State())
	}
}

func TestAnotherProgramDoesNotEndTheNewOne(t *testing.T) {
	f, p := newFake(t)
	db := testDB(t)
	_ = p.Play(db, book, 0, 0)
	f.at(50)
	until(t, "the position", func() bool { return p.State().Pos == 50 })
	other := Program{Key: "other", Title: "Other", Tracks: []Track{{URL: "http://x/o.mp3", Secs: 100}}}
	_ = p.Play(db, other, 0, 0)
	f.say(map[string]any{"event": "end-file", "reason": "stop", "playlist_entry_id": 1})
	f.say(map[string]any{"event": "end-file", "reason": "eof", "playlist_entry_id": 1}) // late
	time.Sleep(50 * time.Millisecond)
	if s := p.State(); !s.On || s.Program.Key != "other" {
		t.Errorf("%+v", s)
	}
	if m, ok := MarkOf(db, book.Key); !ok || m.Secs != 50 || m.From() != 50-backUp {
		t.Errorf("the first one's place: %+v %v", m, ok)
	}
}

func TestABrokenOffRecordingIsTakenUpAgain(t *testing.T) {
	f, p := newFake(t)
	_ = p.Play(testDB(t), book, 0, 0)
	f.at(40)
	until(t, "the position", func() bool { return p.State().Pos == 40 })
	f.end("eof") // sixty seconds early
	until(t, "a second try", func() bool { return f.loads() == 2 })
	f.mu.Lock()
	if f.urls[1] != "http://x/1.mp3" || f.start[1] != "40.0" {
		t.Errorf("%v from %v", f.urls, f.start)
	}
	f.mu.Unlock()
	for i := 3; i <= reloads+1; i++ {
		f.end("error")
		until(t, "one more try", func() bool { return f.loads() == i })
	}
	f.end("error")
	until(t, "an end to it", func() bool { s := p.State(); return s.On && s.Err != "" })
	if !p.Toggle() || p.State().Err != "" || f.loads() != reloads+2 {
		t.Errorf(". does not try again: %+v", p.State())
	}
}

func TestPauseSkipVolumeStop(t *testing.T) {
	f, p := newFake(t)
	db := testDB(t)
	if p.Toggle() || p.Skip(15) != ErrNothing || p.Stop() {
		t.Error("nothing plays yet")
	}
	if p.Louder(db, -30) != 70 {
		t.Error("the volume is not kept")
	}
	_ = p.Play(db, book, 0, 20)
	if f.start[0] != "20.0" || f.props["volume"] != 70.0 {
		t.Errorf("%v %v", f.start, f.props)
	}
	until(t, "it is open", func() bool { return !p.State().Opening })
	p.Toggle()
	if !p.State().Paused || f.props["pause"] != true {
		t.Error("not paused")
	}
	p.Toggle()
	f.at(30)
	p.Skip(15)
	if p.State().Pos != 45 || p.State().Paused {
		t.Errorf("%+v", p.State())
	}
	if !p.Stop() || p.State().On {
		t.Error("not stopped")
	}
	if m, _ := MarkOf(db, book.Key); m.Secs != 45 {
		t.Errorf("place %+v", m)
	}
}

func TestOpeningIsNotPlaying(t *testing.T) {
	f, p := newFake(t)
	f.slow = true
	_ = p.Play(testDB(t), book, 0, 0)
	time.Sleep(50 * time.Millisecond) // the cache says it does not wait
	if !p.State().Opening || p.Skip(15) != ErrOpening {
		t.Errorf("%+v", p.State())
	}
}

func TestOnlyWithAScreen(t *testing.T) {
	_, p := newFake(t)
	p.open = false
	if err := p.Play(nil, book, 0, 0); err != ErrClosed {
		t.Errorf("%v", err)
	}
}

func TestClocks(t *testing.T) {
	for secs, want := range map[int][2]string{5: {"0:05", "5 s"}, 3723: {"1:02:03", "1 h 2 min"}, 1500: {"25:00", "25 min"}, 7190: {"1:59:50", "2 h"}} {
		if Clock(secs) != want[0] || Length(secs) != want[1] {
			t.Errorf("%d: %s, %s", secs, Clock(secs), Length(secs))
		}
	}
}
