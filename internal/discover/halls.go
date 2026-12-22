package discover

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"w5f/internal/doc"
	"w5f/internal/ultan"
)

// The Open Shelves (the owner, 2026-12-22): a room of subjects, wider than
// what the owner already reads ("daha farklı konular da istiyorum, illa
// ilgimle uyuşmak zorunda değil"). Each subject is a door: a random page of
// it, its newest pieces and its sources, each of which can be drawn from
// alone. Every subject is a Deep random family as well, so x and the Daily
// Packet reach the same shelves (hallsources.go has the sources).

// hall is one subject.
type hall struct {
	key  string // the Deep random family it is
	name string
	what string
	from []hallSource
}

// hallSource is a place a subject is read from.
type hallSource struct {
	name, home, what string
	weight           int
	pick             func(context.Context, Env) (target, title string, err error)
	latest           func(context.Context, Env) ([]hallPost, error) // nil: no list by date
}

// hallPost is a piece as a source's list by date gives it.
type hallPost struct {
	href, title, source string
	at                  time.Time
}

// hallFamily is a subject as Deep random draws from it.
type hallFamily struct{ h *hall }

func (f hallFamily) Name() string { return f.h.key }
func (f hallFamily) sources() int { return len(f.h.from) }
func (f hallFamily) Draw(ctx context.Context, env Env) (Draw, error) {
	return drawWeighted(ctx, env, f.h.key, f.h.lit())
}

func (h *hall) lit() []litSource {
	out := make([]litSource, len(h.from))
	for i, s := range h.from {
		out[i] = litSource{s.name, s.weight, s.pick}
	}
	return out
}

func init() {
	for i := range halls {
		if h := &halls[i]; h.key != "folklore" { // a family since the start
			families = append(families, hallFamily{h})
		}
	}
}

func hallByKey(key string) *hall {
	for i := range halls {
		if halls[i].key == key {
			return &halls[i]
		}
	}
	return nil
}

// hallsDraw is the Daily Packet's section of the Open Shelves: any subject
// but folklore, which has a section of its own.
func hallsDraw(ctx context.Context, env Env) (Draw, error) {
	var hs []*hall
	for i := range halls {
		if halls[i].key != "folklore" {
			hs = append(hs, &halls[i])
		}
	}
	return hallFamily{pick(hs)}.Draw(ctx, env)
}

const hallsTarget = "w5f:halls"

// hallTries are the draws a subject's random page is looked for in.
const hallTries = 5

// hallsRoute opens the room ("w5f:halls"), a subject ("w5f:halls/crime") or
// a random page of it ("w5f:halls/crime/random", of one source with ?s=<n>).
func hallsRoute(ctx context.Context, env Env, target string) (*doc.Document, error) {
	if target == hallsTarget {
		return hallsDoc(), nil
	}
	rest, query, _ := strings.Cut(strings.TrimPrefix(target, hallsTarget+"/"), "?")
	key, action, _ := strings.Cut(rest, "/")
	h := hallByKey(key)
	switch {
	case h == nil:
		return nil, errors.New("no such subject on the Open Shelves: " + key)
	case key == listenKey && action != "random":
		return listenRoute(ctx, env, action, query)
	case action == "":
		return hallDoc(ctx, env, h), nil
	case action == "plays" && key == "stage":
		return playsDoc(), nil
	case key == webcomicsKey && action != "random":
		return webcomicRoute(ctx, env, action, query)
	case action != "random":
		return nil, errors.New("unknown address on the Open Shelves: " + target)
	}
	q, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}
	return hallRandom(ctx, env, h, q.Get("s"))
}

// hallRandom opens a random page of a subject, or of one of its sources.
func hallRandom(ctx context.Context, env Env, h *hall, source string) (*doc.Document, error) {
	again := hallsTarget + "/" + h.key + "/random"
	var d Draw
	var page *doc.Document
	var err error
	if source == "" {
		d, page, err = FromShelf(ctx, env, h.key, hallTries)
	} else {
		n, aerr := strconv.Atoi(source)
		if aerr != nil || n < 0 || n >= len(h.from) {
			return nil, errors.New("no such source on this shelf")
		}
		one := *h
		one.from = h.from[n : n+1]
		again += "?s=" + source
		d, page, err = fromFamily(ctx, env, hallFamily{&one}, hallTries)
	}
	if err != nil {
		return nil, err
	}
	bagMu.Lock()
	markSeen(env.DB, d.Target)
	bagMu.Unlock()
	link := func(href, text string) int {
		page.Links = append(page.Links, doc.Link{Href: href, Text: text})
		return len(page.Links)
	}
	_, why, _ := strings.Cut(d.Why, "/")
	page.Blocks = append([]doc.Block{
		doc.Notice{Kind: "info", Text: h.name + " · " + why},
		doc.Paragraph{Text: doc.Inline{{Text: "another like this", Link: link(again, "another")}, {Text: " · "},
			{Text: h.name, Link: link(hallsTarget+"/"+h.key, h.name)}}},
	}, page.Blocks...)
	return page, nil
}

// hallsDoc is the room: its subjects.
func hallsDoc() *doc.Document {
	d := &doc.Document{Title: "The Open Shelves", URL: hallsTarget, Origin: "local", Lang: "en"}
	p := pageBuilder{d}
	var items [][]doc.Block
	for i := range halls {
		h := &halls[i]
		items = append(items, []doc.Block{doc.Paragraph{Text: doc.Inline{
			{Text: h.name, Style: doc.Bold, Link: p.link(hallsTarget+"/"+h.key, h.name)},
			{Text: " — " + h.what, Style: doc.Italic},
			{Text: " · "},
			{Text: "a random page", Link: p.link(hallsTarget+"/"+h.key+"/random", h.name+": a random page")}}}})
	}
	p.add(ultan.Note{Text: "No one asked me for these. That is why I leave them unlocked."}.Blocks(p.link)...)
	p.add(doc.List{Items: items})
	p.para("Deep random (x) and the Daily Packet (p) draw from these shelves too. A site of your own joins one with g → random-add <address> <shelf>.", doc.Italic)
	return d
}

const (
	latestAsk  = 8                // newest posts asked of a source,
	latestEach = 3                // of which so many pieces are taken
	latestShow = 12               // and shown for a subject
	latestWait = 12 * time.Second // for the sources to answer
)

// hallDoc is a subject's page: a random page, its newest pieces, its sources.
func hallDoc(ctx context.Context, env Env, h *hall) *doc.Document {
	d := &doc.Document{Title: h.name, URL: hallsTarget + "/" + h.key, Origin: "local", Lang: "en"}
	p := pageBuilder{d}
	p.para(h.what+".", doc.Italic)
	p.add(doc.Paragraph{Text: doc.Inline{{Text: "A random page from this shelf", Style: doc.Bold, Link: p.link(d.URL+"/random", "a random page")}}})

	posts, silent := hallLatest(ctx, env, h)
	if len(posts) > 0 {
		p.heading("Lately")
		var items [][]doc.Block
		for _, x := range posts {
			items = append(items, []doc.Block{doc.Paragraph{Text: doc.Inline{{Text: x.title, Link: p.link(x.href, x.title)},
				{Text: " — " + x.source + " · " + x.at.Format("2 Jan 2006"), Style: doc.Italic}}}})
		}
		p.add(doc.List{Items: items})
	}
	if len(silent) > 0 {
		p.para("No answer just now from "+strings.Join(silent, ", ")+".", doc.Italic)
	}

	p.heading("Sources")
	var items [][]doc.Block
	for i, s := range h.from {
		in := doc.Inline{{Text: s.name, Style: doc.Bold, Link: p.link(s.home, s.name)}, {Text: " — " + s.what, Style: doc.Italic}}
		c := webcomicOf(s)
		if c != nil && c.Mark(env.DB) > 0 {
			n := c.Mark(env.DB)
			in = append(in, doc.Span{Text: " · "}, doc.Span{Text: "go on from " + strconv.Itoa(n), Link: p.link(webcomicTarget(c, n), s.name+": go on")})
		}
		if c == nil || !c.Story { // a story is read from its beginning
			in = append(in, doc.Span{Text: " · "}, doc.Span{Text: "a random one", Link: p.link(d.URL+"/random?s="+strconv.Itoa(i), s.name+": a random one")})
		}
		items = append(items, []doc.Block{doc.Paragraph{Text: in}})
	}
	p.add(doc.List{Items: items})
	return d
}

// hallLatest asks a subject's sources side by side for their newest pieces,
// newest first; silent are those that did not answer.
func hallLatest(ctx context.Context, env Env, h *hall) (posts []hallPost, silent []string) {
	if env.Fetcher == nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, latestWait)
	defer cancel()
	got := make([][]hallPost, len(h.from))
	errs := make([]error, len(h.from))
	var wg sync.WaitGroup
	for i, s := range h.from {
		if s.latest == nil {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], errs[i] = s.latest(ctx, env)
		}()
	}
	wg.Wait()
	for i, s := range h.from {
		if errs[i] != nil {
			silent = append(silent, s.name)
		}
		for _, x := range got[i] {
			x.source = s.name
			posts = append(posts, x)
		}
	}
	slices.SortStableFunc(posts, func(a, b hallPost) int { return b.at.Compare(a.at) })
	return posts[:min(len(posts), latestShow)], silent
}
