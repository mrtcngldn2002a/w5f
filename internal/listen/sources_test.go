package listen

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"w5f/internal/fetch"
)

func TestRadioListIsWhole(t *testing.T) {
	total, scripts := 0, 0
	for i := range Radio() {
		s := &Radio()[i]
		if s.Item == "" || len(s.Eps) < 15 || s.Years() == "" && s.Eps[0].Date != "" {
			t.Errorf("%s: %q, %d episodes, %s", s.Key, s.Item, len(s.Eps), s.Years())
		}
		if SeriesByKey(s.Key) != s {
			t.Errorf("%s is there twice", s.Key)
		}
		for n, e := range s.Eps {
			total++
			if e.Script != "" {
				scripts++
			}
			if u, err := url.Parse(s.Track(n).URL); err != nil || !strings.HasSuffix(u.Path, e.File) || e.Secs < 600 || strings.TrimSpace(e.Title) == "" {
				t.Errorf("%s %d: %+v %v", s.Key, n, e, err)
			}
		}
	}
	if total < 4500 || scripts < 400 {
		t.Errorf("%d episodes, %d transcripts", total, scripts)
	}
	if y := SeriesByKey("xminusone").Years(); y != "1955–58" {
		t.Error(y)
	}
	hits := FindRadio("mars heaven")
	if len(hits) < 2 {
		t.Errorf("%d", len(hits))
	}
	if len(FindRadio("suspense")) > 20 {
		t.Error("a series' name lists all of it")
	}
}

func serve(t *testing.T, body func(q url.Values) string) (*fetch.Fetcher, string) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body(r.URL.Query()))
	}))
	t.Cleanup(srv.Close)
	f := fetch.New("", "test")
	f.HostGap = 0
	return f, srv.URL
}

func TestLibriVoxBook(t *testing.T) {
	f, u := serve(t, func(q url.Values) string {
		if q.Get("id") != "271" {
			return `{"books":[]}`
		}
		return `{"books":[{"title":"Dracula &amp; Co","description":"A <em>classic<\/em>.","url_text_source":"https:\/\/www.gutenberg.org\/etext\/345","copyright_year":"1897","totaltimesecs":59469,
		"url_librivox":"https:\/\/librivox.org\/dracula\/","authors":[{"first_name":"Bram","last_name":"Stoker","dob":"1847","dod":"1912"}],"genres":[{"id":"16","name":"Horror"}],
		"sections":[{"title":"Chapter 01","listen_url":"https:\/\/x\/1.mp3","playtime":"2218","readers":[{"display_name":"Kara"}]},{"title":"lost","listen_url":"","playtime":"1","readers":[]}]}]}`
	})
	old := librivoxAPI
	librivoxAPI = u
	defer func() { librivoxAPI = old }()
	b, err := LibriVox(context.Background(), f, 271)
	if err != nil {
		t.Fatal(err)
	}
	if b.Title != "Dracula & Co" || b.About != "A classic." || b.Authors[0] != "Bram Stoker (1847–1912)" || len(b.Parts) != 1 ||
		b.Parts[0].Secs != 2218 || b.Parts[0].Reader != "Kara" || b.Genres[0] != "Horror" {
		t.Errorf("%+v", b)
	}
	if _, err := LibriVox(context.Background(), f, 5); err == nil {
		t.Error("a book that is not there")
	}
}

func TestDrawAndFindBooks(t *testing.T) {
	var asked []url.Values
	f, u := serve(t, func(q url.Values) string {
		asked = append(asked, q)
		return `{"response":{"numFound":19258,"docs":[{"call_number":"271","title":"Dracula","creator":["Bram Stoker","X"],"runtime":"16:31:09"},{"title":"A bundle"}]}}`
	})
	old := archiveFind
	archiveFind = u
	defer func() { archiveFind = old }()
	for range 20 {
		b, err := RandomBook(context.Background(), f, true)
		if err != nil || b.ID != 271 || b.By != "Bram Stoker, X" {
			t.Fatalf("%+v %v", b, err)
		}
	}
	for _, q := range asked {
		var page int
		fmt.Sscan(q.Get("page"), &page)
		if page < 1 || page*50 > listDepth || !strings.Contains(q.Get("q"), "dramatic") {
			t.Errorf("%v", q)
		}
	}
	asked = nil
	if l, n, err := Find(context.Background(), f, `poe: "raven" OR)`); err != nil || len(l) != 1 || n != 19258 {
		t.Errorf("%v %d %v", l, n, err)
	}
	if q := asked[0].Get("q"); !strings.HasSuffix(q, `("poe" AND "raven" AND "OR")`) {
		t.Error(q)
	}
	if _, _, err := Find(context.Background(), f, `"()`); err == nil {
		t.Error("no words")
	}
}

func TestResolve(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/a b.mp3":
			http.Redirect(w, r, "/there/a%20b.mp3", http.StatusFound)
		case "/lost.mp3":
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	if got := resolve(srv.URL + "/a%20b.mp3"); got != srv.URL+"/there/a%20b.mp3" {
		t.Error(got)
	}
	if got := resolve(srv.URL + "/lost.mp3"); got != srv.URL+"/lost.mp3" {
		t.Error(got)
	}
}

func TestFirstCard(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cards")
	os.WriteFile(p, []byte(" 0 [Intel          ]: HDA-Intel - HDA Intel\n                      HDA Intel at 0xfebfc000 irq 27\n"), 0o644)
	if got := firstCard(p); got != "alsa/sysdefault:CARD=Intel" {
		t.Error(got)
	}
	if got := firstCard(p + "x"); got != "" {
		t.Error(got)
	}
}
