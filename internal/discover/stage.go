package discover

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"

	"w5f/internal/doc"
	"w5f/internal/fetch"
	"w5f/internal/htmlconv"
)

// Scripts and plays, the last door of the Open Shelves (the owner,
// 2026-12-22: "farklı medium lar düşünebiliriz"). A film's script is read
// from IMSDb itself, one at a time, as the owner decided; nothing of it is
// kept beyond the page cache.

// --- films ---

var imsdb = "https://imsdb.com"

// filmPick draws a film from IMSDb's list, and finds its script on the page
// about it; a few have none.
func filmPick(ctx context.Context, env Env) (string, string, error) {
	var err error
	for range 3 {
		var about, title string
		about, title, err = listPick(ctx, env.Fetcher, imsdb+"/all-scripts.html", "a[href]", func(u *url.URL) bool {
			return strings.HasPrefix(u.Path, "/Movie Scripts/")
		})
		if err != nil {
			return "", "", err
		}
		var gq *goquery.Document
		var base *url.URL
		if gq, base, err = get(ctx, env.Fetcher, about); err != nil {
			if ctx.Err() != nil {
				return "", "", ctx.Err()
			}
			continue
		}
		script := ""
		gq.Find("a[href]").EachWithBreak(func(_ int, a *goquery.Selection) bool {
			if u, uerr := base.Parse(a.AttrOr("href", "")); uerr == nil && htmlconv.IsFilm(u) {
				script = u.String()
			}
			return script == ""
		})
		if script != "" {
			return script, title, nil
		}
		err = errors.New("no script of " + title)
	}
	return "", "", err
}

// --- radio ---

var (
	radioBase   = "https://www.genericradio.com/"
	reRadioRow  = regexp.MustCompile(`(\d+) scripts?\s*</td>\s*<td>\s*<a href=["']?/?(series/\w+)["']?>([^<]+)</a>`)
	radioScript = []byte("scriptbody")
)

const radioMin = 12000 // bytes of a page that holds a whole script

// radioPick draws a show of old radio: a series by how many scripts it has,
// then one of them that is on the site itself (others are links to scans).
func radioPick(ctx context.Context, env Env) (string, string, error) {
	b, err := listed(ctx, env.Fetcher, radioBase+"library")
	if err != nil {
		return "", "", err
	}
	rows := reRadioRow.FindAllSubmatch(b, -1)
	if len(rows) == 0 {
		return "", "", errors.New("no series in the library")
	}
	w := make([]int, len(rows))
	for i, r := range rows {
		w[i], _ = strconv.Atoi(string(r[1]))
	}
	err = errors.New("no whole script drawn")
	for n, i := range weightedOrder(w) {
		if n == 6 {
			break
		}
		show, title, lerr := listPick(ctx, env.Fetcher, radioBase+string(rows[i][2]), "a[href]", func(u *url.URL) bool {
			return strings.HasPrefix(u.Path, "/show/")
		})
		if lerr != nil {
			if ctx.Err() != nil {
				return "", "", ctx.Err()
			}
			err = lerr
			continue
		}
		u, perr := url.Parse(show)
		if perr != nil {
			continue
		}
		resp, gerr := env.Fetcher.Get(ctx, u, fetch.Options{})
		if gerr != nil {
			if ctx.Err() != nil {
				return "", "", ctx.Err()
			}
			err = gerr
			continue
		}
		if len(resp.Body) >= radioMin && strings.Contains(string(resp.Body), string(radioScript)) {
			return show, title + " (" + cleanTitle(string(rows[i][3])) + ")", nil
		}
	}
	return "", "", err
}

// --- plays ---

// pg_plays.tsv: the single plays of some hundred and fifty dramatists on
// Project Gutenberg (scripts/pg_plays.py makes it from the catalogue).
//
//go:embed pg_plays.tsv
var pgPlaysTSV string

var pgPlays = sync.OnceValue(func() []pgBook {
	var out []pgBook
	for _, l := range strings.Split(strings.TrimSpace(pgPlaysTSV), "\n") {
		if f := strings.Split(l, "\t"); len(f) == 3 {
			if n, err := strconv.Atoi(f[0]); err == nil {
				out = append(out, pgBook{n: n, title: f[1], author: f[2]})
			}
		}
	}
	return out
})

const playsTarget = hallsTarget + "/stage/plays"

// playsDoc lists the plays by who wrote them.
func playsDoc() *doc.Document {
	d := &doc.Document{Title: "Plays on Project Gutenberg", URL: playsTarget, Origin: "local", Lang: "en"}
	p := pageBuilder{d}
	by := map[string][]pgBook{}
	for _, b := range pgPlays() {
		by[b.author] = append(by[b.author], b)
	}
	family := func(a string) string { return a[strings.LastIndex(a, " ")+1:] + " " + a }
	for _, a := range slices.SortedFunc(maps.Keys(by), func(a, b string) int { return strings.Compare(family(a), family(b)) }) {
		p.heading(a)
		var items [][]doc.Block
		for _, b := range by[a] {
			items = append(items, []doc.Block{doc.Paragraph{Text: doc.Inline{{Text: b.title, Link: p.link(pgHTML(b.n), b.title)}}}})
		}
		p.add(doc.List{Items: items})
	}
	return d
}

func playPick(context.Context, Env) (string, string, error) {
	b := pick(pgPlays())
	return pgHTML(b.n), b.label(), nil
}

var wikisourceAPI = "https://en.wikisource.org/w/api.php"

// wikisourcePlayWords: a play whole on its page has this many words; the
// page of a longer one is only its contents.
const wikisourcePlayWords = 3000

// wikisourcePlayPick draws from Wikisource's plays by year, with their
// translations and the one-act plays of old magazines.
func wikisourcePlayPick(ctx context.Context, env Env) (string, string, error) {
	q := url.Values{"action": {"query"}, "format": {"json"}, "list": {"search"}, "srnamespace": {"0"}, "srsort": {"random"},
		"srlimit": {"30"}, "srprop": {"wordcount"}, "srsearch": {`deepcat:"Plays by year"`}}
	b, _, err := rawDo(ctx, env.Fetcher, "GET", wikisourceAPI+"?"+q.Encode(), nil, nil)
	if err != nil {
		return "", "", err
	}
	var r struct {
		Query struct {
			Search []struct {
				Title     string `json:"title"`
				Wordcount int    `json:"wordcount"`
			} `json:"search"`
		} `json:"query"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return "", "", err
	}
	for _, i := range rand.Perm(len(r.Query.Search)) {
		if s := r.Query.Search[i]; s.Wordcount >= wikisourcePlayWords && !strings.HasPrefix(s.Title, "Plays ") {
			target := "https://en.wikisource.org/wiki/" + strings.ReplaceAll(url.PathEscape(strings.ReplaceAll(s.Title, " ", "_")), "%2F", "/")
			return target, wikisourceTitle(target), nil
		}
	}
	return "", "", fmt.Errorf("no whole play among %d", len(r.Query.Search))
}
