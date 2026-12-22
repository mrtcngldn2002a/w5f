package discover

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"w5f/internal/doc"
	"w5f/internal/listen"
	"w5f/internal/store"
)

// linkTo is the text of the inline that carries a link.
func linkTo(d *doc.Document, href string) string {
	for _, b := range d.Blocks {
		if p, ok := b.(doc.Paragraph); ok {
			for _, s := range p.Text {
				if s.Link > 0 && d.Links[s.Link-1].Href == href {
					return s.Text
				}
			}
		}
	}
	return ""
}

func TestEpisodeWithItsTranscript(t *testing.T) {
	env := testEnv(t)
	env.Load = func(_ context.Context, target string) (*doc.Document, error) {
		if target != "https://www.genericradio.com/show/1ac589335d584bbd" {
			t.Errorf("asked for %s", target)
		}
		return &doc.Document{Title: "X Minus One: Mars Is Heaven", URL: target, Links: []doc.Link{{Href: "https://e.org/first"}},
			Blocks: []doc.Block{doc.Paragraph{Text: doc.Inline{{Text: "CAPTAIN: ", Link: 1}, {Text: "Mars!"}}}}}, nil
	}
	s := listen.SeriesByKey("xminusone")
	n := -1
	for i, e := range s.Eps {
		if e.Script == "1ac589335d584bbd" {
			n = i
		}
	}
	target := episodeTarget(s, n)
	d, err := Route(context.Background(), target, env)
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "Mars Is Heaven" || d.URL != target || !strings.Contains(d.Byline, "8 May 1955") || d.Prev == "" || d.Next == "" {
		t.Errorf("%q %q %q", d.Title, d.URL, d.Byline)
	}
	if linkTo(d, target+"?play=1") != "▶ Listen" || linkTo(d, "https://e.org/first") != "CAPTAIN: " {
		t.Errorf("the links are mixed up: %+v", d.Links)
	}
	if v := Judge(d, listenKey); !v.OK() {
		t.Error(v.Reasons)
	}
	// Left in the middle, it goes on from there.
	mark(t, env.DB, target, 0, 1, 700)
	d, _ = Route(context.Background(), target, env)
	if linkTo(d, target+"?play") != "▶ Go on listening" || !strings.Contains(hallText(d), "at 11:40") {
		t.Error("the place is not shown")
	}
	// Asked to play where there is no screen, the page still opens.
	d, err = Route(context.Background(), target+"?play=1", env)
	if err != nil || d.URL != target || !strings.Contains(fmt.Sprintf("%v", d.Blocks[0]), "does not play") {
		t.Errorf("%v %v", err, d.Blocks[0])
	}
	env.Load = func(context.Context, string) (*doc.Document, error) { return nil, errors.New("down") }
	if d, err = Route(context.Background(), target, env); err != nil || linkTo(d, target+"?play") == "" {
		t.Errorf("without its transcript it is not to be heard: %v", err)
	}
}

func mark(t *testing.T, db *store.DB, key string, n, of, secs int) {
	t.Helper()
	if err := db.Set("listen:marks", fmt.Sprintf(`[{"key":%q,"title":"Begun","n":%d,"of":%d,"secs":%d}]`, key, n, of, secs)); err != nil {
		t.Fatal(err)
	}
}

func TestBookPage(t *testing.T) {
	env := testEnv(t)
	b := &listen.Book{ID: 271, Title: "Dracula", Authors: []string{"Bram Stoker (1847–1912)"}, Text: "https://www.gutenberg.org/etext/345", Secs: 59469,
		Parts: []listen.Part{{Track: listen.Track{Title: "Chapter 01", Secs: 2218}, Reader: "Kara"}, {Track: listen.Track{Secs: 60}}}}
	mark(t, env.DB, bookTarget(271), 1, 2, 30)
	d := bookListenDoc(env, b, nil)
	txt := hallText(d)
	for _, want := range []string{"▶ Go on listening", "part 2 of 2, at 0:30", "Project Gutenberg", "Chapter 01 — 37 min · read by Kara", "Part 2 — 1 min · you are here", "16 h 31 min"} {
		if !strings.Contains(txt, want) {
			t.Errorf("no %q in\n%s", want, txt)
		}
	}
	if linkTo(d, pgHTML(345)) == "" {
		t.Error("the text is not Gutenberg's whole book")
	}
	if got, where := readAlong("https://archive.org/details/x/page/n5"); got == "" || where != "archive.org" {
		t.Error(got, where)
	}
	if got, _ := readAlong(""); got != "" {
		t.Error(got)
	}
}

func TestListeningShelf(t *testing.T) {
	env := testEnv(t)
	mark(t, env.DB, "w5f:halls/listen/book/271", 2, 27, 724)
	d, err := Route(context.Background(), listenTarget, env)
	if err != nil {
		t.Fatal(err)
	}
	txt := hallText(d)
	for _, want := range []string{"Go on listening", "part 3 of 27, at 12:04", "Radio: detectives", "X Minus One", "1955–58", "LibriVox"} {
		if !strings.Contains(txt, want) {
			t.Errorf("no %q", want)
		}
	}
	h := hallByKey(listenKey)
	if len(h.from) != len(listen.SeriesList())+2 {
		t.Errorf("%d sources", len(h.from))
	}
	for _, s := range h.from[2:] {
		target, title, err := s.pick(context.Background(), env)
		if err != nil || title == "" {
			t.Errorf("%s: %v", s.name, err)
		}
		if _, err := Route(context.Background(), target, env); err != nil {
			t.Errorf("%s: %v", target, err)
		}
		page, err := Route(context.Background(), s.home, env)
		if err != nil || len(page.Links) < 15 {
			t.Errorf("%s: %v", s.home, err)
		}
	}
	for _, bad := range []string{"/radio/nothing", "/radio/escape/0", "/radio/escape/9999", "/book/x", "/else"} {
		if _, err := Route(context.Background(), listenTarget+bad, env); err == nil {
			t.Errorf("%s opened", bad)
		}
	}
	if v := Judge(&doc.Document{Title: "Nothing to hear"}, listenKey); v.OK() {
		t.Error("a page without a recording passes")
	}
}
