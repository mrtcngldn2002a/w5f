package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"w5f/internal/listen"
	"w5f/internal/store"
)

// The player's line (Y4, 2026-12-22): while a recording plays, one line
// over the bottom bar says what and where, on every page, and the keys that
// work it work everywhere.

type listenTick struct{}

const (
	skipSecs   = 15
	volumeStep = 5
)

func listenAgain() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return listenTick{} })
}

// listenSync takes the player's state over to the screen, and makes room
// for its line or gives the room back. It returns the next look at it.
func (m *Model) listenSync() tea.Cmd {
	was := m.heard.On
	m.heard = listen.Default.State()
	if was != m.heard.On && m.cur != nil {
		m.clamp()
		if m.cur.focus > 0 && m.cur.focus <= len(m.cur.layout.Focus) && !was {
			// The line took the last row: the selection stays in sight.
			if l := m.cur.layout.Focus[m.cur.focus-1].Line; l == m.cur.offset+m.bodyHeight() {
				m.cur.offset++
				m.clamp()
			}
		}
	}
	if !m.heard.On {
		m.ticking = false
		return nil
	}
	if m.ticking {
		return nil
	}
	m.ticking = true
	return listenAgain()
}

// listenDid is what a key did to the player.
type listenDid struct{ status string }

// playerKey works the player; ok is false when the key is not one of its.
func (m Model) playerKey(s string) (tea.Model, tea.Cmd, bool) {
	do := func(f func() string) (tea.Model, tea.Cmd, bool) {
		// Off the screen's own path: the player may take a moment to answer.
		return m, func() tea.Msg { return listenDid{f()} }, true
	}
	const nothing = "nothing is playing · g → listen"
	switch s {
	case ".":
		return do(func() string {
			if listen.Default.Toggle() {
				return ""
			}
			return nothing
		})
	case "shift+left", "shift+right":
		by := float64(skipSecs)
		if s == "shift+left" {
			by = -by
		}
		return do(func() string {
			switch err := listen.Default.Skip(by); err {
			case nil:
				return ""
			case listen.ErrNothing:
				return nothing
			default:
				return err.Error()
			}
		})
	case "alt+up", "alt+down":
		by := volumeStep
		if s == "alt+down" {
			by = -by
		}
		return do(func() string {
			db, err := store.Default()
			if err != nil {
				return "error: " + err.Error()
			}
			return fmt.Sprintf("volume %d%%", listen.Default.Louder(db, by))
		})
	}
	return m, nil, false
}

func stopListening() tea.Msg {
	if listen.Default.Stop() {
		return listenDid{"stopped · your place is kept (g → listen)"}
	}
	return listenDid{"nothing is playing"}
}

// playerLine is the player's line.
func (m Model) playerLine() string {
	s := m.heard
	sign, keys := "▶", ". pause · shift+← → 15 s"
	switch {
	case s.Err != "":
		sign, keys = "■", ". try again · g → stop"
	case s.Opening:
		sign, keys = "…", ". pause · g → stop"
	case s.Waiting && !s.Paused:
		sign = "…"
	case s.Paused:
		sign, keys = "❚❚", ". go on · g → stop"
	}
	where := listen.Clock(int(s.Pos))
	if s.Dur > 0 {
		where += " / " + listen.Clock(int(s.Dur))
	}
	switch {
	case s.Err != "":
		where = s.Err
	case s.Opening:
		where = "opening, at " + where
	}
	name := s.Program.Title
	if n := len(s.Program.Tracks); n > 1 {
		name += fmt.Sprintf(" · %d/%d %s", s.N+1, n, s.Track().Title)
	} else if s.Program.By != "" {
		name += " · " + s.Program.By
	}
	right := "  " + where + "  "
	if w := m.width - ansi.StringWidth(right) - ansi.StringWidth(keys) - 30; w >= 0 {
		right += keys + " "
	}
	left := " " + sign + " "
	room := max(m.width-ansi.StringWidth(left)-ansi.StringWidth(right), 0)
	name = ansi.Truncate(name, room, "…")
	pad := strings.Repeat(" ", max(room-ansi.StringWidth(name), 0))
	return ansi.Truncate(m.theme.Bar().Render(left+name+pad)+m.theme.BarDim().Render(right), m.width, "")
}

// playsHere: the address plays something of the page shown, which is drawn
// again in its place.
func (m Model) playsHere(href string) bool {
	page, _, ok := strings.Cut(href, "?play")
	return ok && m.cur != nil && strings.HasPrefix(page, "w5f:halls/listen/") && m.cur.doc.URL == page
}
