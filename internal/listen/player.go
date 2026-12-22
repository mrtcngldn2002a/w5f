// Package listen plays audiobooks and old radio while W5F is read
// (Y4, the owner, 2026-12-22): what there is to hear (LibriVox's catalogue,
// radio series kept by the Internet Archive), the player (mpv, without a
// window), and where each recording was left. The recordings are played from
// where they are; none is kept.
package listen

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"w5f/internal/store"
)

// Track is one recording: a chapter, an episode.
type Track struct {
	Title string
	URL   string
	Secs  int // 0: not known
}

// Program is what is played in one go, track after track.
type Program struct {
	Key    string // its page's address, by which its place is kept
	Title  string
	By     string
	Tracks []Track
}

// State is the player as the screen shows it.
type State struct {
	On      bool // something is playing, or paused
	Program Program
	N       int // the track, from 0
	Pos     float64
	Dur     float64
	Paused  bool
	Opening bool   // on its way: nothing has been heard of it yet
	Waiting bool   // for the network, in the middle of it
	Err     string // why it stopped
}

// Track is the one playing.
func (s State) Track() Track {
	if s.N < 0 || s.N >= len(s.Program.Tracks) {
		return Track{}
	}
	return s.Program.Tracks[s.N]
}

const (
	pollEvery = time.Second
	saveEvery = 10  // polls between two saves of the place
	backUp    = 4.0 // seconds heard again when going on
	cutShort  = 20  // seconds missing at the end: the network broke off
	reloads   = 3   // times a broken-off recording is taken up again
)

// Player plays one program at a time.
type Player struct {
	launch func() (*conn, error)
	way    func(string) string // resolve; nil: addresses are taken as they are

	op sync.Mutex // one command sequence at a time
	mu sync.Mutex // st, k, db
	st State
	k  *conn
	db *store.DB

	entry int // mpv's number for the recording loaded last
	tries int
	open  bool // W5F's screen is there to play for
}

// Default is W5F's player.
var Default = &Player{launch: startMpv, way: resolve}

// Open lets the player play: only W5F's own screen does, not a page printed
// by a command.
func (p *Player) Open() { p.mu.Lock(); p.open = true; p.mu.Unlock() }

// State is what the player does now.
func (p *Player) State() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.st
}

// ErrClosed: no screen to play for.
var ErrClosed = errors.New("recordings play in W5F itself, not from a command")

// Play plays a program from a track (from 0) and a second of it.
func (p *Player) Play(db *store.DB, prog Program, n int, at float64) error {
	if n < 0 || n >= len(prog.Tracks) {
		return fmt.Errorf("%s has %d parts", prog.Title, len(prog.Tracks))
	}
	p.op.Lock()
	defer p.op.Unlock()
	p.mu.Lock()
	open, k := p.open, p.k
	p.mu.Unlock()
	if !open {
		return ErrClosed
	}
	p.save()
	if k == nil {
		var err error
		if k, err = p.launch(); err != nil {
			return err
		}
		p.mu.Lock()
		p.k = k
		p.mu.Unlock()
		if db != nil {
			_, _ = k.do("set_property", "volume", float64(Volume(db)))
		}
		_, _ = k.do("observe_property", 1, "paused-for-cache")
		go p.follow(k)
	}
	p.mu.Lock()
	p.db = db
	p.st = State{On: true, Program: prog, N: n, Pos: at, Dur: float64(prog.Tracks[n].Secs), Opening: true}
	p.tries = 0
	p.mu.Unlock()
	return p.load(k, n, at)
}

// load has mpv take up track n at a second of it. The caller holds op.
func (p *Player) load(k *conn, n int, at float64) error {
	p.mu.Lock()
	t := p.st.Program.Tracks[n]
	p.st.N, p.st.Pos, p.st.Err, p.st.Paused = n, at, "", false
	p.st.Opening, p.st.Waiting = true, false
	p.st.Dur = float64(t.Secs)
	p.mu.Unlock()
	if _, err := k.do("set_property", "start", fmt.Sprintf("%.1f", max(at, 0))); err != nil {
		return p.fail(err)
	}
	_, _ = k.do("set_property", "pause", false)
	addr := t.URL
	if p.way != nil {
		addr = p.way(addr)
	}
	d, err := k.do("loadfile", addr, "replace")
	if err != nil {
		return p.fail(err)
	}
	var r struct {
		Entry int `json:"playlist_entry_id"`
	}
	_ = json.Unmarshal(d, &r)
	p.entry = r.Entry
	return nil
}

func (p *Player) fail(err error) error {
	p.mu.Lock()
	p.st.Err, p.st.Paused = err.Error(), true
	p.st.Opening, p.st.Waiting = false, false
	p.mu.Unlock()
	return err
}

// follow watches mpv until it closes: where it is, and what ends.
func (p *Player) follow(k *conn) {
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	polls := 0
	for {
		select {
		case e, ok := <-k.events:
			if !ok {
				p.save()
				p.mu.Lock()
				if p.k == k {
					p.k, p.st.On = nil, false
				}
				p.mu.Unlock()
				k.c.Close()
				return
			}
			p.heard(k, e)
		case <-t.C:
			s := p.State()
			if !s.On || s.Paused {
				continue
			}
			pos, ok := k.float("time-pos")
			if !ok {
				continue // still opening
			}
			dur, _ := k.float("duration")
			p.mu.Lock()
			if p.st.N == s.N && p.st.Program.Key == s.Program.Key {
				p.st.Pos = pos
				if dur > 0 {
					p.st.Dur = dur
				}
			}
			p.mu.Unlock()
			if polls++; polls%saveEvery == 0 {
				p.save()
			}
		}
	}
}

func (p *Player) heard(k *conn, e event) {
	switch e.Name {
	case "playback-restart":
		p.mu.Lock()
		p.st.Opening = false
		p.mu.Unlock()
	case "property-change":
		if e.Prop == "paused-for-cache" {
			p.mu.Lock()
			p.st.Waiting = string(e.Data) == "true"
			p.mu.Unlock()
		}
	case "end-file":
		if e.Why != "eof" && e.Why != "error" {
			return // stopped, or another taken up in its place
		}
		p.op.Lock()
		defer p.op.Unlock()
		if e.Entry != 0 && p.entry != 0 && e.Entry != p.entry {
			return
		}
		p.ended(k, e)
	}
}

// ended goes on after a recording: with the next one, with the rest of one
// the network broke off, or not at all. The caller holds op.
func (p *Player) ended(k *conn, e event) {
	s := p.State()
	short := s.Dur > 0 && s.Dur-s.Pos > cutShort
	if (e.Why == "error" || short) && p.tries < reloads {
		p.tries++
		time.Sleep(time.Duration(p.tries-1) * time.Second)
		_ = p.load(k, s.N, s.Pos)
		return
	}
	if e.Why == "error" || short {
		p.save()
		why := e.Error
		if why == "" {
			why = "it broke off"
		}
		_ = p.fail(errors.New("the recording does not play: " + why))
		return
	}
	p.tries = 0
	if s.N+1 < len(s.Program.Tracks) {
		if p.load(k, s.N+1, 0) == nil {
			p.save()
		}
		return
	}
	p.mu.Lock()
	db := p.db
	p.mu.Unlock()
	forget(db, s.Program.Key) // heard to the end
	p.mu.Lock()
	p.st, p.k = State{}, nil
	p.mu.Unlock()
	_, _ = k.do("quit")
}

func (p *Player) save() {
	p.mu.Lock()
	db, s := p.db, p.st
	p.mu.Unlock()
	if db != nil && s.On && (s.Pos > 0 || s.N > 0) {
		keep(db, s)
	}
}

// Toggle pauses, or goes on; it reports whether there was anything to.
func (p *Player) Toggle() bool {
	p.op.Lock()
	defer p.op.Unlock()
	p.mu.Lock()
	k, s := p.k, p.st
	p.mu.Unlock()
	if k == nil || !s.On {
		return false
	}
	if s.Err != "" {
		p.tries = 0
		_ = p.load(k, s.N, s.Pos)
		return true
	}
	if _, err := k.do("set_property", "pause", !s.Paused); err != nil {
		_ = p.fail(err)
		return true
	}
	p.mu.Lock()
	p.st.Paused = !s.Paused
	p.mu.Unlock()
	p.save()
	return true
}

// ErrOpening: a recording still on its way has no place to move from.
var ErrOpening = errors.New("still opening the recording")

// ErrNothing: nothing plays.
var ErrNothing = errors.New("nothing is playing")

// Skip moves by seconds, back or ahead.
func (p *Player) Skip(secs float64) error {
	p.op.Lock()
	defer p.op.Unlock()
	p.mu.Lock()
	k, on, opening := p.k, p.st.On && p.st.Err == "", p.st.Opening
	p.mu.Unlock()
	if k == nil || !on {
		return ErrNothing
	}
	if opening {
		return ErrOpening
	}
	if _, err := k.do("seek", secs, "relative"); err != nil {
		return err
	}
	if pos, ok := k.float("time-pos"); ok {
		p.mu.Lock()
		p.st.Pos = pos
		p.mu.Unlock()
	}
	return nil
}

// Louder changes the volume by so many hundredths and returns it; the volume
// is kept.
func (p *Player) Louder(db *store.DB, by int) int {
	v := min(max(Volume(db)+by, 0), 130)
	_ = db.Set(volumeKey, fmt.Sprint(v))
	p.mu.Lock()
	k := p.k
	p.mu.Unlock()
	if k != nil {
		_, _ = k.do("set_property", "volume", float64(v))
	}
	return v
}

// Stop ends the playing; the place is kept.
func (p *Player) Stop() bool {
	p.op.Lock()
	defer p.op.Unlock()
	p.save()
	p.mu.Lock()
	k, on := p.k, p.st.On
	p.k, p.st = nil, State{}
	p.mu.Unlock()
	if k != nil {
		_, _ = k.do("quit")
		k.c.Close()
	}
	return on
}
