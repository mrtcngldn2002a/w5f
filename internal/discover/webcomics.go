package discover

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"strconv"
	"strings"
	"time"

	"w5f/internal/doc"
	"w5f/internal/webcomic"
)

// The web comics of the Open Shelves (Y3, the owner, 2026-12-22): a comic's
// own page ("w5f:halls/webcomics/xkcd": where the reader is, its chapters)
// and a page of it ("w5f:halls/webcomics/xkcd/614", the picture drawn in it,
// ] and [ to the next and the one before). ?here keeps the reader's place
// at that page; ?drawn is a page Deep random opened, which moves no place.
// The full-screen viewer reads the same comic in its own colours
// ("w5f:comics/web/xkcd/614").

const webcomicsKey = "webcomics"
const webcomicsTarget = hallsTarget + "/" + webcomicsKey

func webcomicTarget(c *webcomic.Comic, n int) string {
	return fmt.Sprintf("%s/%s/%d", webcomicsTarget, c.Key, n)
}

func webcomicViewer(c *webcomic.Comic, n int) string {
	return fmt.Sprintf("w5f:comics/web/%s/%d", c.Key, n)
}

// webcomicSources are the comics as a subject's sources.
func webcomicSources() []hallSource {
	var out []hallSource
	for _, c := range webcomic.All {
		w := 2
		if c.Story {
			w = 1
		}
		out = append(out, hallSource{c.Name, webcomicsTarget + "/" + c.Key, c.What + " (" + c.By + ")", w, webcomicPick(c), nil})
	}
	return out
}

// webcomicOf is the comic a source is, or nil.
func webcomicOf(s hallSource) *webcomic.Comic {
	key, ok := strings.CutPrefix(s.home, webcomicsTarget+"/")
	if !ok {
		return nil
	}
	return webcomic.ByKey(key)
}

// webcomicPick draws any number of a strip; of a story the page the reader
// is at, or its first: a page out of its middle tells nothing and spoils
// what comes before it.
func webcomicPick(c *webcomic.Comic) func(context.Context, Env) (string, string, error) {
	return func(ctx context.Context, env Env) (string, string, error) {
		if c.Story {
			n := max(c.Mark(env.DB), 1)
			return webcomicTarget(c, n) + "?drawn", "page " + strconv.Itoa(n), nil
		}
		last, err := c.Last(ctx, env.Fetcher)
		if err != nil {
			return "", "", err
		}
		n := 1 + rand.IntN(last)
		if n == 404 {
			n++
		}
		return webcomicTarget(c, n) + "?drawn", "no. " + strconv.Itoa(n), nil
	}
}

// webcomicRoute opens a comic's own page or one of its numbers: action is
// what follows the shelf's address ("xkcd", "xkcd/614", "xkcd/latest").
func webcomicRoute(ctx context.Context, env Env, action, query string) (*doc.Document, error) {
	key, no, _ := strings.Cut(action, "/")
	c := webcomic.ByKey(key)
	if c == nil {
		return nil, errors.New("no such web comic on the Open Shelves: " + key)
	}
	q, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}
	if no == "" {
		return webcomicDoc(ctx, env, c), nil
	}
	last, lastErr := c.Last(ctx, env.Fetcher)
	n := last
	if no == "latest" {
		if lastErr != nil {
			return nil, lastErr
		}
	} else if n, err = strconv.Atoi(no); err != nil {
		return nil, errors.New("not a number of " + c.Name + ": " + no)
	} else if lastErr == nil && n > last {
		return nil, fmt.Errorf("%s has %d pages so far", c.Name, last)
	}
	pg, err := c.Page(ctx, env.Fetcher, n)
	if err != nil {
		return nil, err
	}
	switch {
	case q.Has("drawn"):
	case q.Has("here"):
		_ = c.SetMark(env.DB, n)
	default:
		c.Turn(env.DB, n)
	}
	return webcomicPageDoc(ctx, env, c, pg, last, q.Has("drawn")), nil
}

// webcomicPageDoc is one page of a comic.
func webcomicPageDoc(ctx context.Context, env Env, c *webcomic.Comic, pg webcomic.Page, last int, drawn bool) *doc.Document {
	name := pg.Title
	switch {
	case c.Story:
	case name == strconv.Itoa(pg.N):
		name = "no. " + name
	default:
		name = fmt.Sprintf("%s (no. %d)", name, pg.N)
	}
	d := &doc.Document{Title: c.Name + ": " + name, URL: webcomicTarget(c, pg.N), Lang: "en", Origin: "live", Pictures: true}
	if drawn {
		d.URL += "?drawn"
	}
	p := pageBuilder{d}
	chapter, of := "", ""
	if c.Story {
		if chs, err := c.Chapters(ctx, env.Fetcher); err == nil {
			chapter = webcomic.ChapterOf(chs, pg.N)
		}
		if last > 0 {
			of = fmt.Sprintf("%d of %d", pg.N, last)
		}
	}
	d.Byline = joinNonEmpty(" · ", c.By, pg.Date, chapter, of)

	line := doc.Inline{{Text: "Read on in the viewer", Style: doc.Bold, Link: p.link(webcomicViewer(c, pg.N), "read on in the viewer")},
		{Text: " (in colour; space turns the page)", Style: doc.Italic}}
	if n := c.Step(pg.N, -1, last); n > 0 {
		d.Prev = webcomicTarget(c, n)
		line = append(line, doc.Span{Text: " · "}, doc.Span{Text: "←\u00a0before", Link: p.link(d.Prev, "the one before")})
	}
	if n := c.Step(pg.N, 1, last); n > 0 {
		d.Next = webcomicTarget(c, n)
		line = append(line, doc.Span{Text: " · "}, doc.Span{Text: "next\u00a0→", Link: p.link(d.Next, "the next one")})
	}
	p.add(doc.Paragraph{Text: line})

	for i, src := range pg.Images {
		im := doc.Image{Src: src, Alt: c.Name + ", " + name}
		if i == len(pg.Images)-1 {
			im.Caption = pg.Said
		}
		p.add(im)
	}
	for _, t := range pg.Notes {
		p.para(t, 0)
	}

	foot := doc.Inline{{Text: "all of " + c.Name, Link: p.link(webcomicsTarget+"/"+c.Key, c.Name)}}
	if c.Mark(env.DB) != pg.N {
		foot = append(foot, doc.Span{Text: " · "}, doc.Span{Text: "keep my place here", Link: p.link(webcomicTarget(c, pg.N)+"?here", "keep my place here")})
	}
	foot = append(foot, doc.Span{Text: " · "}, doc.Span{Text: "this page at its own site", Link: p.link(pg.Home, "at its own site")})
	p.add(doc.Rule{}, doc.Paragraph{Text: foot})
	return d
}

// webcomicDoc is a comic's own page; it opens without its site too, with
// the reader's place.
func webcomicDoc(ctx context.Context, env Env, c *webcomic.Comic) *doc.Document {
	d := &doc.Document{Title: c.Name, URL: webcomicsTarget + "/" + c.Key, Byline: c.By, Origin: "local", Lang: "en"}
	p := pageBuilder{d}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	last, err := c.Last(ctx, env.Fetcher)
	p.para(strings.ToUpper(c.What[:1])+c.What[1:]+".", doc.Italic)
	if err != nil {
		p.add(doc.Notice{Kind: "warn", Text: "Its site does not answer just now: " + err.Error()})
	}

	var items [][]doc.Block
	item := func(text string, n int, after string) {
		items = append(items, []doc.Block{doc.Paragraph{Text: doc.Inline{
			{Text: text, Style: doc.Bold, Link: p.link(webcomicTarget(c, n), text)},
			{Text: after, Style: doc.Italic}, {Text: " · "},
			{Text: "in the viewer", Link: p.link(webcomicViewer(c, n), text+", in the viewer")}}}})
	}
	mark := c.Mark(env.DB)
	if mark > 0 {
		at := fmt.Sprintf(" — you are at %d", mark)
		if last > 0 {
			at += fmt.Sprintf(" of %d", last)
		}
		item("Go on", mark, at)
	}
	item("From the beginning", 1, "")
	if last > 0 {
		item("The newest", last, fmt.Sprintf(" — %d", last))
	}
	if h := hallByKey(webcomicsKey); h != nil && !c.Story {
		for i, s := range h.from {
			if webcomicOf(s) == c {
				items = append(items, []doc.Block{doc.Paragraph{Text: doc.Inline{{Text: "A random one", Style: doc.Bold,
					Link: p.link(webcomicsTarget+"/random?s="+strconv.Itoa(i), "a random one")}}}})
			}
		}
	}
	p.add(doc.List{Items: items})

	if chs, err := c.Chapters(ctx, env.Fetcher); err == nil && len(chs) > 0 {
		p.heading("Chapters")
		at := ""
		if mark > 0 {
			at = webcomic.ChapterOf(chs, mark)
		}
		var items [][]doc.Block
		for _, ch := range chs {
			in := doc.Inline{{Text: ch.Name, Link: p.link(webcomicTarget(c, ch.N), ch.Name)}, {Text: fmt.Sprintf(" — page %d", ch.N), Style: doc.Italic}}
			if ch.Name == at {
				in = append(in, doc.Span{Text: " · you are here", Style: doc.Bold})
			}
			items = append(items, []doc.Block{doc.Paragraph{Text: in}})
		}
		p.add(doc.List{Items: items})
	}
	p.para("Any page of it: g → "+webcomicsTarget+"/"+c.Key+"/<number>. Your place moves on as you turn the pages, here and in the viewer; a page opened out of turn leaves it, unless you keep it there.", doc.Italic)
	p.add(doc.Paragraph{Text: doc.Inline{{Text: "Its own site", Link: p.link(c.Home, "its own site")}, {Text: " · "},
		{Text: "Web comics", Link: p.link(webcomicsTarget, "Web comics")}}})
	return d
}
