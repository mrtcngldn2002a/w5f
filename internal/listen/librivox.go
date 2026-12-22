package listen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math/rand/v2"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"w5f/internal/fetch"
)

// LibriVox: public-domain books read aloud by volunteers, whose recordings
// are in the public domain too. The catalogue gives a book whole (its
// sections, who reads them, where its text is); the Internet Archive, which
// keeps the recordings, searches and lists them, with LibriVox's number for
// each.
var (
	librivoxAPI = "https://librivox.org/api/feed/audiobooks/"
	archiveFind = "https://archive.org/advancedsearch.php"
)

// Book is a LibriVox recording.
type Book struct {
	ID      int
	Title   string
	Authors []string
	About   string
	Genres  []string
	Year    string // of the text
	Text    string // its address
	Home    string // its page at LibriVox
	Secs    int
	Parts   []Part
}

// Part is a section of a book.
type Part struct {
	Track
	Reader string
}

// Tracks are its sections as the player takes them.
func (b *Book) Tracks() []Track {
	out := make([]Track, len(b.Parts))
	for i, p := range b.Parts {
		out[i] = p.Track
	}
	return out
}

type person struct {
	First string `json:"first_name"`
	Last  string `json:"last_name"`
	Born  string `json:"dob"`
	Died  string `json:"dod"`
}

func (p person) String() string {
	name := strings.TrimSpace(p.First + " " + p.Last)
	if name != "" && p.Born != "" && p.Died != "" {
		name += " (" + p.Born + "–" + p.Died + ")"
	}
	return name
}

var reTag = regexp.MustCompile(`<[^>]*>`)

// plain is a line of LibriVox's as text.
func plain(s string) string {
	return strings.TrimSpace(html.UnescapeString(reTag.ReplaceAllString(s, "")))
}

func get(ctx context.Context, f *fetch.Fetcher, raw string, into any) error {
	if f == nil {
		return errors.New("offline")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	resp, err := f.Get(ctx, u, fetch.Options{})
	if err != nil {
		return err
	}
	return json.Unmarshal(resp.Body, into)
}

// LibriVox reads a book of the catalogue by its number.
func LibriVox(ctx context.Context, f *fetch.Fetcher, id int) (*Book, error) {
	var r struct {
		Books []struct {
			Title    string   `json:"title"`
			About    string   `json:"description"`
			Text     string   `json:"url_text_source"`
			Year     string   `json:"copyright_year"`
			Home     string   `json:"url_librivox"`
			Secs     int      `json:"totaltimesecs"`
			Authors  []person `json:"authors"`
			Genres   []struct{ Name string }
			Sections []struct {
				Title   string `json:"title"`
				URL     string `json:"listen_url"`
				Secs    string `json:"playtime"`
				Readers []struct {
					Name string `json:"display_name"`
				} `json:"readers"`
			} `json:"sections"`
		} `json:"books"`
	}
	q := url.Values{"format": {"json"}, "extended": {"1"}, "id": {strconv.Itoa(id)}}
	if err := get(ctx, f, librivoxAPI+"?"+q.Encode(), &r); err != nil {
		return nil, fmt.Errorf("LibriVox: %w", err)
	}
	if len(r.Books) == 0 {
		return nil, fmt.Errorf("LibriVox has no recording %d", id)
	}
	in := r.Books[0]
	b := &Book{ID: id, Title: plain(in.Title), About: plain(in.About), Year: in.Year, Text: in.Text, Home: in.Home, Secs: in.Secs}
	if b.Year == "0" {
		b.Year = ""
	}
	for _, a := range in.Authors {
		if s := a.String(); s != "" {
			b.Authors = append(b.Authors, s)
		}
	}
	for _, g := range in.Genres {
		b.Genres = append(b.Genres, plain(g.Name))
	}
	for _, s := range in.Sections {
		if !strings.HasPrefix(s.URL, "http") {
			continue
		}
		secs, _ := strconv.Atoi(s.Secs)
		p := Part{Track: Track{Title: plain(s.Title), URL: s.URL, Secs: secs}}
		var who []string
		for _, x := range s.Readers {
			who = append(who, plain(x.Name))
		}
		if len(who) > 3 {
			who = append(who[:3], "others")
		}
		p.Reader = strings.Join(who, ", ")
		b.Parts = append(b.Parts, p)
	}
	if len(b.Parts) == 0 {
		return nil, errors.New("LibriVox lists no recordings of " + b.Title)
	}
	return b, nil
}

// Found is a book as the Archive's list gives it.
type Found struct {
	ID     int
	Title  string
	By     string
	Length string
}

const (
	inEnglish = `collection:librivoxaudio AND language:(eng OR English)`
	// aloud are the plays and the readings with a voice for each part.
	aloud     = ` AND subject:("dramatic reading" OR "dramatic readings" OR play OR plays OR drama)`
	listDepth = 10000 // the Archive lists no further than this
)

// text reads a field that is a word or a list of them.
type text string

func (t *text) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*t = text(s)
		return nil
	}
	var l []string
	if err := json.Unmarshal(b, &l); err != nil {
		return err
	}
	*t = text(strings.Join(l, ", "))
	return nil
}

func archiveList(ctx context.Context, f *fetch.Fetcher, query, sort string, rows, page int) ([]Found, int, error) {
	var r struct {
		Response struct {
			Found int `json:"numFound"`
			Docs  []struct {
				Number text `json:"call_number"`
				Title  text `json:"title"`
				By     text `json:"creator"`
				Length text `json:"runtime"`
			} `json:"docs"`
		} `json:"response"`
	}
	q := url.Values{"q": {query}, "fl[]": {"call_number", "title", "creator", "runtime"}, "sort[]": {sort},
		"rows": {strconv.Itoa(rows)}, "page": {strconv.Itoa(page)}, "output": {"json"}}
	if err := get(ctx, f, archiveFind+"?"+q.Encode(), &r); err != nil {
		return nil, 0, fmt.Errorf("the Internet Archive: %w", err)
	}
	var out []Found
	for _, d := range r.Response.Docs {
		if n, err := strconv.Atoi(string(d.Number)); err == nil && n > 0 {
			out = append(out, Found{ID: n, Title: plain(string(d.Title)), By: string(d.By), Length: string(d.Length)})
		}
	}
	return out, r.Response.Found, nil
}

// RandomBook draws a book in English; plays draws from the plays and the
// readings by several voices alone.
func RandomBook(ctx context.Context, f *fetch.Fetcher, plays bool) (Found, error) {
	q := inEnglish
	if plays {
		q += aloud
	}
	const rows = 50
	// How many there are; then a page of them, from either end, since the
	// list is only given ten thousand deep.
	_, n, err := archiveList(ctx, f, q, "publicdate asc", rows, 1)
	if err != nil {
		return Found{}, err
	}
	at := rand.IntN(max(n, 1))
	sort := "publicdate asc"
	if at >= listDepth {
		at, sort = min(n-1-at, listDepth-1), "publicdate desc"
	}
	l, _, err := archiveList(ctx, f, q, sort, rows, at/rows+1)
	if err != nil {
		return Found{}, err
	}
	if len(l) == 0 {
		return Found{}, errors.New("no recording drawn")
	}
	return l[rand.IntN(len(l))], nil
}

var reNotWord = regexp.MustCompile(`[^\p{L}\p{N}'’.\s-]+`)

// Find looks for books by the words of their title, writer and summary.
func Find(ctx context.Context, f *fetch.Fetcher, words string) ([]Found, int, error) {
	var ws []string
	for _, w := range strings.Fields(reNotWord.ReplaceAllString(words, " ")) {
		if w = strings.Trim(w, "-.'’"); w != "" {
			ws = append(ws, `"`+w+`"`)
		}
	}
	if len(ws) == 0 {
		return nil, 0, errors.New("no words to look for")
	}
	return archiveList(ctx, f, inEnglish+" AND ("+strings.Join(ws, " AND ")+")", "downloads desc", 40, 1)
}
