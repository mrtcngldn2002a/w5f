package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"w5f/internal/doc"
	"w5f/internal/listen"
)

func TestPlayerLine(t *testing.T) {
	m := wide(New("", "test"))
	rows := len(plainView(m))
	body := m.bodyHeight()
	m.heard = listen.State{On: true, N: 1, Pos: 724, Dur: 1880, Program: listen.Program{Title: "Dracula", By: "Bram Stoker",
		Tracks: []listen.Track{{Title: "Chapter 01"}, {Title: "Chapter 02"}}}}
	v := plainView(m)
	if len(v) != rows || m.bodyHeight() != body-1 {
		t.Fatalf("%d rows for %d, body %d for %d", len(v), rows, m.bodyHeight(), body)
	}
	line := v[len(v)-2]
	for _, want := range []string{"▶ Dracula · 2/2 Chapter 02", "12:04 / 31:20", ". pause"} {
		if !strings.Contains(line, want) {
			t.Errorf("no %q in %q", want, line)
		}
	}
	for _, w := range []int{40, 60, 80, 116, 200} {
		m.width = w
		for _, s := range []listen.State{m.heard, {On: true, Err: "the recording does not play: it broke off", Program: m.heard.Program}, {On: true, Paused: true}, {On: true, Waiting: true, Program: m.heard.Program}, {On: true, Opening: true, Program: m.heard.Program}} {
			n := m
			n.heard = s
			if got := ansi.StringWidth(n.playerLine()); got != w {
				t.Errorf("width %d: %d %q", w, got, ansi.Strip(n.playerLine()))
			}
		}
	}
}

func TestPlayerKeys(t *testing.T) {
	m := wide(New("", "test"))
	for _, k := range []tea.KeyPressMsg{{Code: '.', Text: "."}, {Code: tea.KeyRight, Mod: tea.ModShift}} {
		_, cmd := m.Update(k)
		if cmd == nil {
			t.Fatalf("%s does nothing", k)
		}
		msg, ok := cmd().(listenDid)
		if !ok || !strings.HasPrefix(msg.status, "nothing is playing") {
			t.Errorf("%s: %+v", k, msg)
		}
		next, _ := m.Update(msg)
		if !strings.Contains(strings.Join(plainView(next.(Model)), "\n"), "nothing is playing") {
			t.Errorf("%s says nothing", k)
		}
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModAlt})
	if msg := cmd().(listenDid); msg.status != "volume 105%" {
		t.Errorf("%+v", msg)
	}
	// In a prompt . is a letter.
	m.mode = modeGoto
	next, _ := m.Update(tea.KeyPressMsg{Code: '.', Text: "."})
	if next.(Model).gotoBuf != "." {
		t.Error("no . in the prompt")
	}
}

func TestPlayingRedrawsThePage(t *testing.T) {
	m := wide(New("", "test"))
	m.cur = newPage("w5f:halls/listen/book/1", &doc.Document{Title: "B", URL: "w5f:halls/listen/book/1"})
	m.relayout()
	if !m.playsHere("w5f:halls/listen/book/1?play=2") || m.playsHere("w5f:halls/listen/book/12?play=2") || m.playsHere("w5f:halls/listen/book/1") {
		t.Error("playsHere")
	}
}
