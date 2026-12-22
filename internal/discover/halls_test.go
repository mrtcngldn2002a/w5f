package discover

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"w5f/internal/doc"
	"w5f/internal/ultan"
)

func hallText(d *doc.Document) string {
	var b strings.Builder
	var walk func([]doc.Block)
	walk = func(bs []doc.Block) {
		for _, x := range bs {
			switch x := x.(type) {
			case doc.Paragraph:
				for _, s := range x.Text {
					b.WriteString(s.Text)
				}
				b.WriteByte('\n')
			case doc.Heading:
				for _, s := range x.Text {
					b.WriteString(s.Text)
				}
				b.WriteByte('\n')
			case doc.Notice:
				b.WriteString(x.Text + "\n")
			case doc.List:
				for _, it := range x.Items {
					walk(it)
				}
			}
		}
	}
	walk(d.Blocks)
	return b.String()
}

// Every subject is a shelf of Deep random with a bar of its own and Ultan's
// words for it, and every source says what it is and where it lives.
func TestHallsAreShelves(t *testing.T) {
	seen := map[string]bool{}
	for _, h := range halls {
		if seen[h.key] {
			t.Errorf("two subjects called %s", h.key)
		}
		seen[h.key] = true
		if FamilyByName(h.key) == nil {
			t.Errorf("%s is not a Deep random family", h.key)
		}
		if _, ok := shelfBars[h.key]; !ok {
			t.Errorf("%s has no bar", h.key)
		}
		if n := ultan.Shelf(nil, h.key, today0); strings.Contains(n.Text, "I do not know") {
			t.Errorf("Ultan has no words for %s", h.key)
		}
		for _, s := range h.from {
			if s.name == "" || s.what == "" || s.weight < 1 || s.pick == nil || !strings.HasPrefix(s.home, "http") && !strings.HasPrefix(s.home, hallsTarget) {
				t.Errorf("%s: %q is not whole", h.key, s.name)
			}
		}
	}
}

func words(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }

func TestWPSourcePassesOverNoticesAndFiller(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-WP-Total", "4")
		if r.URL.Query().Get("categories") != "7" {
			t.Errorf("the filter is lost: %s", r.URL)
		}
		fmt.Fprintf(w, `[{"link":"https://b.example/notice","date_gmt":"2026-12-01T00:00:00","title":{"rendered":"A notice"},"content":{"rendered":"<p>short</p>"}},
{"link":"https://b.example/dump","date_gmt":"2026-12-02T00:00:00","title":{"rendered":"Weekend Link Dump"},"content":{"rendered":"<p>%s</p>"}},
{"link":"https://b.example/essay","date_gmt":"2026-12-03T00:00:00","title":{"rendered":"The Wreck &amp; the Reef"},"content":{"rendered":"<p>%s</p>"}}]`, words(400), words(400))
	}))
	defer srv.Close()
	s := wpSource("B", srv.URL, "", "categories=7", 300, 1, "x")
	env := Env{Fetcher: testFetcher()}
	for range 5 {
		href, title, err := s.pick(context.Background(), env)
		if err != nil || href != "https://b.example/essay" || title != "The Wreck & the Reef" {
			t.Fatalf("drawn %q %q %v", href, title, err)
		}
	}
	ps, err := s.latest(context.Background(), env)
	if err != nil || len(ps) != 2 || ps[0].at.IsZero() {
		t.Fatalf("latest: %v %v", ps, err)
	}
}

func TestBlogSourceReadsBlogger(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"feed":{"openSearch$totalResults":{"$t":"9"},"entry":[
{"title":{"$t":"Newspaper Clipping of the Day"},"published":{"$t":"2026-12-02T08:00:00.000-08:00"},"content":{"$t":"<b>%s</b>"},"link":[{"rel":"alternate","href":"https://s.example/clip"}]},
{"title":{"$t":"The Vanishing Miller"},"published":{"$t":"2026-12-01T08:00:00.000-08:00"},"content":{"$t":"%s"},"link":[{"rel":"self","href":"https://s.example/feed"},{"rel":"alternate","href":"https://s.example/miller"}]}]}}`, words(600), words(600))
	}))
	defer srv.Close()
	s := blogSource("S", srv.URL, 500, 1, "x")
	href, title, err := s.pick(context.Background(), Env{Fetcher: testFetcher()})
	if err != nil || href != "https://s.example/miller" || title != "The Vanishing Miller" {
		t.Fatalf("drawn %q %q %v", href, title, err)
	}
}

func TestHallPages(t *testing.T) {
	post := func(ctx context.Context, env Env) (string, string, error) { return "https://a.example/one", "One", nil }
	from := []hallSource{
		{"Alpha", "https://a.example/", "the first", 1, post, func(context.Context, Env) ([]hallPost, error) {
			return []hallPost{{href: "https://a.example/new", title: "New from Alpha", at: today0}}, nil
		}},
		{"Beta", "https://b.example/", "the second", 1, post, func(context.Context, Env) ([]hallPost, error) { return nil, errors.New("down") }},
	}
	swap(t, &halls, []hall{{"crime", "Crime & disaster", "what went wrong", from}})
	env := testEnv(t, hallFamily{&halls[0]})
	env.Fetcher = testFetcher()

	d, err := Route(context.Background(), "w5f:halls", env)
	if err != nil || !strings.Contains(hallText(d), "Crime & disaster — what went wrong") {
		t.Fatalf("the room: %v\n%s", err, hallText(d))
	}
	d, err = Route(context.Background(), "w5f:halls/crime", env)
	if err != nil {
		t.Fatal(err)
	}
	txt := hallText(d)
	for _, want := range []string{"A random page from this shelf", "New from Alpha", "No answer just now from Beta.", "Alpha — the first"} {
		if !strings.Contains(txt, want) {
			t.Errorf("the subject's page lacks %q:\n%s", want, txt)
		}
	}
	for _, target := range []string{"w5f:halls/crime/random", "w5f:halls/crime/random?s=1"} {
		d, err = Route(context.Background(), target, env)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(hallText(d), "One") || d.Links[0].Href != target {
			t.Errorf("%s: %s, another at %v", target, hallText(d), d.Links)
		}
	}
	for _, bad := range []string{"w5f:halls/none", "w5f:halls/crime/random?s=9", "w5f:halls/crime/x"} {
		if _, err := Route(context.Background(), bad, env); err == nil {
			t.Errorf("%s opens", bad)
		}
	}
}

func TestSmithPickReadsLinksFromTheBase(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><base href="https://x.example/Thayer/"></head><body>
<a href="E/Roman/Texts/secondary/SMIGRA/home.html">home</a> <a href="
E/Roman/Texts/secondary/SMIGRA*/A.html#Abortio">Abortio</a>
<a href="
E/Roman/Texts/secondary/SMIGRA*/Abacus.html
">Abacus</a></body></html>`)
	}))
	defer srv.Close()
	swap(t, &thayer, srv.URL+"/")
	href, title, err := smithPick(context.Background(), Env{Fetcher: testFetcher()})
	if err != nil || href != srv.URL+"/E/Roman/Texts/secondary/SMIGRA*/Abacus.html" || title != "Abacus" {
		t.Errorf("drawn %q %q %v", href, title, err)
	}
}

func TestChaptersOfAVoyage(t *testing.T) {
	book := `<html><body><p><a href="#c1">CHAPTER I</a> <a href="#c2">193</a> <a href="#ix">Index</a></p>
<h2 id="c1">CHAPTER I</h2><p>` + words(900) + `</p><h2 id="c2">CHAPTER II<br>The Ice</h2><p>` + words(900) + `</p><h2 id="ix">Index</h2><p>` + words(900) + `</p></body></html>`
	if ps := pgPieces([]byte(book)); len(ps) != 0 {
		t.Errorf("chapters taken for stories: %v", ps)
	}
	if ps := pgChapters([]byte(book)); len(ps) != 2 || ps[1].id != "c2" || ps[1].title != "Chapter II The Ice" && ps[1].title != "CHAPTER II The Ice" {
		t.Errorf("chapters: %v", ps)
	}
}

var today0 = time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
