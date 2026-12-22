package discover

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"w5f/internal/doc"
)

func TestFilmPick(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/all-scripts.html":
			fmt.Fprint(w, `<a href="/genre/Action">Action</a> <a href="/Movie Scripts/Alien Script.html">Alien</a>`)
		case "/Movie Scripts/Alien Script.html":
			fmt.Fprint(w, `<a href="/">home</a> <a href="https://imsdb.com/scripts/Alien.html">Read it</a>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	swap(t, &imsdb, srv.URL)
	href, title, err := filmPick(context.Background(), Env{Fetcher: testFetcher()})
	if err != nil || href != "https://imsdb.com/scripts/Alien.html" || title != "Alien" {
		t.Errorf("drawn %q %q %v", href, title, err)
	}
}

func TestRadioPickPassesOverStubs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/library":
			fmt.Fprint(w, `<table><tr><td> 9 scripts </td><td> <a href=series/stubs>Stubs</a> </td></tr><tr><td> 1 script </td><td> <a href=series/quiet>Quiet &amp; Please</a> </td></tr></table>`)
		case "/series/stubs":
			fmt.Fprint(w, `<a href="/show/A">A scan</a>`)
		case "/series/quiet":
			fmt.Fprint(w, `<a href="/show/B">The Thing</a>`)
		case "/show/A":
			fmt.Fprint(w, `<div class='scriptbody'></div>`)
		case "/show/B":
			fmt.Fprint(w, `<div class='scriptbody'>`+strings.Repeat("<p>ED:</p><p>Yes.</p>", 900)+`</div>`)
		}
	}))
	defer srv.Close()
	swap(t, &radioBase, srv.URL+"/")
	for range 4 {
		href, title, err := radioPick(context.Background(), Env{Fetcher: testFetcher()})
		if err != nil || href != srv.URL+"/show/B" || title != "The Thing (Quiet & Please)" {
			t.Fatalf("drawn %q %q %v", href, title, err)
		}
	}
}

func TestWikisourcePlayPick(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"query":{"search":[{"title":"The Cid","wordcount":90},{"title":"Poet Lore/Petr Vok","wordcount":22000}]}}`)
	}))
	defer srv.Close()
	swap(t, &wikisourceAPI, srv.URL)
	href, title, err := wikisourcePlayPick(context.Background(), Env{Fetcher: testFetcher()})
	if err != nil || href != "https://en.wikisource.org/wiki/Poet_Lore/Petr_Vok" || title != "Petr Vok (Poet Lore)" {
		t.Errorf("drawn %q %q %v", href, title, err)
	}
}

func TestPlaysList(t *testing.T) {
	if n := len(pgPlays()); n < 400 {
		t.Fatalf("%d plays", n)
	}
	d, err := Route(context.Background(), playsTarget, Env{})
	if err != nil || len(d.Links) != len(pgPlays()) {
		t.Fatalf("%v, %d links", err, len(d.Links))
	}
}

// A play's lines are short, and it is reading matter all the same.
func TestJudgeAPlay(t *testing.T) {
	d := &doc.Document{Title: "The Boor", URL: "https://x.example/boor"}
	for range 300 {
		d.Blocks = append(d.Blocks, doc.Speech{Who: "Luka", Text: doc.Inline{{Text: "Yes, ma'am, someone is asking."}}})
	}
	if v := Judge(d, "stage"); !v.OK() {
		t.Errorf("turned away: %v", v.Reasons)
	}
}
