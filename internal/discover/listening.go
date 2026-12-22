package discover

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"w5f/internal/doc"
	"w5f/internal/listen"
)

// The recordings of the Open Shelves (Y4, the owner, 2026-12-22): books read
// aloud (LibriVox) and old radio, played while W5F is read. A book's page is
// "w5f:halls/listen/book/271", a series' "w5f:halls/listen/radio/escape", an
// episode's "w5f:halls/listen/radio/escape/12", with its transcript under it
// where there is one; "?play" plays from where it was left, "?play=3" the
// third part. "w5f:halls/listen/find?q=" looks for a recording.

const listenKey = "listen"
const listenTarget = hallsTarget + "/" + listenKey

func bookTarget(id int) string { return fmt.Sprintf("%s/book/%d", listenTarget, id) }

func seriesTarget(s *listen.Series) string { return listenTarget + "/radio/" + s.Key }

func episodeTarget(s *listen.Series, n int) string {
	return fmt.Sprintf("%s/%d", seriesTarget(s), n+1)
}

// ListenFind is the address that looks for a recording.
func ListenFind(words string) string {
	return listenTarget + "/find?" + url.Values{"q": {words}}.Encode()
}

const librivoxHome = "https://librivox.org/"

// listenSources are the shelf's sources: half of what is drawn from it is
// LibriVox's.
func listenSources() []hallSource {
	book := func(plays bool) func(context.Context, Env) (string, string, error) {
		return func(ctx context.Context, env Env) (string, string, error) {
			b, err := listen.RandomBook(ctx, env.Fetcher, plays)
			return bookTarget(b.ID), b.Title, err
		}
	}
	out := []hallSource{
		{"LibriVox", librivoxHome, "nineteen thousand books, stories and poems, read aloud by volunteers", 20, book(false), nil},
		{"LibriVox, in voices", librivoxHome, "plays, and novels read with a voice for each part", 8, book(true), nil},
	}
	for _, s := range listen.SeriesList() { // their episodes are read when they are asked for
		out = append(out, hallSource{s.Name, seriesTarget(&s), s.What, 1, radioEpisodePick(s.Key), nil})
	}
	return out
}

// radioEpisodePick draws an episode, one with a transcript half the time
// where the series has some.
func radioEpisodePick(key string) func(context.Context, Env) (string, string, error) {
	return func(context.Context, Env) (string, string, error) {
		s := listen.SeriesByKey(key)
		if s == nil || len(s.Eps) == 0 {
			return "", "", errors.New("no episodes of " + key)
		}
		n := rand.IntN(len(s.Eps))
		if rand.IntN(2) == 0 {
			var read []int
			for i, e := range s.Eps {
				if e.Script != "" && !e.Other {
					read = append(read, i)
				}
			}
			if len(read) > 0 {
				n = pick(read)
			}
		}
		return episodeTarget(s, n), s.Eps[n].Title, nil
	}
}

// listenRoute opens the shelf's pages: action is what follows its address.
func listenRoute(ctx context.Context, env Env, action, query string) (*doc.Document, error) {
	q, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}
	kind, rest, _ := strings.Cut(action, "/")
	switch kind {
	case "":
		return listenDoc(env), nil
	case "find":
		return listenFindDoc(ctx, env, strings.TrimSpace(q.Get("q")))
	case "book":
		id, err := strconv.Atoi(rest)
		if err != nil || id < 1 {
			return nil, errors.New("not a number of LibriVox's: " + rest)
		}
		b, err := listen.LibriVox(ctx, env.Fetcher, id)
		if err != nil {
			return nil, err
		}
		prog := listen.Program{Key: bookTarget(id), Title: b.Title, By: strings.Join(b.Authors, ", "), Tracks: b.Tracks()}
		perr := playAsked(env, prog, q)
		return bookListenDoc(env, b, perr), nil
	case "radio":
		key, no, one := strings.Cut(rest, "/")
		s := listen.SeriesByKey(key)
		if s == nil {
			return nil, errors.New("no such series on the shelf: " + key)
		}
		if !one {
			return seriesDoc(env, s), nil
		}
		n, err := strconv.Atoi(no)
		if err != nil || n < 1 || n > len(s.Eps) {
			return nil, fmt.Errorf("%s has %d episodes here", s.Name, len(s.Eps))
		}
		prog := listen.Program{Key: episodeTarget(s, n-1), Title: s.Eps[n-1].Title, By: s.Name, Tracks: []listen.Track{s.Track(n - 1)}}
		perr := playAsked(env, prog, q)
		return episodeDoc(ctx, env, s, n-1, perr), nil
	}
	return nil, errors.New("unknown address on the Open Shelves: " + action)
}

// playAsked plays what the address asks for: ?play from where it was left,
// ?play=<n> a part from its beginning.
func playAsked(env Env, prog listen.Program, q url.Values) error {
	if !q.Has("play") {
		return nil
	}
	n, at := 0, 0.0
	if v := q.Get("play"); v != "" {
		i, err := strconv.Atoi(v)
		if err != nil {
			return errors.New("not a part: " + v)
		}
		n = i - 1
	} else if m, ok := listen.MarkOf(env.DB, prog.Key); ok && m.N < len(prog.Tracks) {
		n, at = m.N, m.From()
	}
	return listen.Default.Play(env.DB, prog, n, at)
}

const listenKeysLine = "Plays while you read on: . pauses and goes on · shift+← → 15 seconds · alt+↑ ↓ louder, softer · g → stop. Your place is kept."

// markSpan is where a recording was left: "part 3 of 27, at 12:04".
func markSpan(m listen.Mark) string {
	at := "at " + listen.Clock(m.Secs)
	if m.Of > 1 {
		return fmt.Sprintf("part %d of %d, %s", m.N+1, m.Of, at)
	}
	return at
}

// playLine is the line that plays a program.
func playLine(p pageBuilder, env Env, key, first string) doc.Paragraph {
	if m, ok := listen.MarkOf(env.DB, key); ok {
		return doc.Paragraph{Text: doc.Inline{{Text: "▶ Go on listening", Style: doc.Bold, Link: p.link(key+"?play", "go on listening")},
			{Text: " — " + markSpan(m), Style: doc.Italic}, {Text: " · "},
			{Text: "from the beginning", Link: p.link(key+"?play=1", "from the beginning")}}}
	}
	return doc.Paragraph{Text: doc.Inline{{Text: "▶ " + first, Style: doc.Bold, Link: p.link(key+"?play=1", first)}}}
}

func playNotice(p pageBuilder, err error) {
	if err != nil {
		p.add(doc.Notice{Kind: "warn", Text: "It does not play: " + err.Error()})
	}
}

var reGutenbergNo = regexp.MustCompile(`gutenberg\.org/(?:etext|ebooks|files|cache/epub)/(\d+)`)

// readAlong is where a book's text is read: Gutenberg's page of the whole
// book, or the address LibriVox gives.
func readAlong(text string) (target, where string) {
	if m := reGutenbergNo.FindStringSubmatch(text); m != nil {
		n, _ := strconv.Atoi(m[1])
		return pgHTML(n), "Project Gutenberg"
	}
	u, err := url.Parse(text)
	if err != nil || u.Host == "" {
		return "", ""
	}
	return text, strings.TrimPrefix(u.Host, "www.")
}

// bookListenDoc is a book's page: what it is, its text, its parts.
func bookListenDoc(env Env, b *listen.Book, perr error) *doc.Document {
	key := bookTarget(b.ID)
	d := &doc.Document{Title: b.Title, URL: key, Byline: strings.Join(b.Authors, ", "), Origin: "live", Lang: "en"}
	p := pageBuilder{d}
	playNotice(p, perr)
	p.add(playLine(p, env, key, "Listen from the beginning"))
	if t, where := readAlong(b.Text); t != "" {
		p.add(doc.Paragraph{Text: doc.Inline{{Text: "Read the text along with it", Style: doc.Bold, Link: p.link(t, b.Title+": the text")},
			{Text: " — at " + where + "; the voice goes on as you open it", Style: doc.Italic}}})
	}
	p.para(b.About, 0)
	p.para(joinNonEmpty(" · ", listen.Length(b.Secs), b.Year, strings.Join(b.Genres, ", ")), doc.Italic)

	mark, marked := listen.MarkOf(env.DB, key)
	p.heading("Parts")
	var items [][]doc.Block
	for i, x := range b.Parts {
		title := x.Title
		if title == "" {
			title = "Part " + strconv.Itoa(i+1)
		}
		in := doc.Inline{{Text: title, Link: p.link(key+"?play="+strconv.Itoa(i+1), title)},
			{Text: " — " + joinNonEmpty(" · ", listen.Length(x.Secs), readBy(x.Reader)), Style: doc.Italic}}
		if marked && mark.N == i {
			in = append(in, doc.Span{Text: " · you are here", Style: doc.Bold})
		}
		items = append(items, []doc.Block{doc.Paragraph{Text: in}})
	}
	p.add(doc.List{Items: items, Ordered: true})
	p.para(listenKeysLine, doc.Italic)
	foot := doc.Inline{}
	if strings.HasPrefix(b.Home, "http") {
		foot = append(foot, doc.Span{Text: "Its page at LibriVox", Link: p.link(b.Home, "at LibriVox")}, doc.Span{Text: " · "})
	}
	foot = append(foot, doc.Span{Text: "Read aloud & old radio", Link: p.link(listenTarget, "the shelf")})
	p.add(doc.Rule{}, doc.Paragraph{Text: foot})
	return d
}

func readBy(who string) string {
	if who == "" {
		return ""
	}
	return "read by " + who
}

func episodeDate(e listen.Episode) string {
	t, err := time.Parse("2006-01-02", e.Date)
	if err != nil {
		return ""
	}
	return t.Format("2 January 2006")
}

// episodeDoc is an episode's page, its transcript under it.
func episodeDoc(ctx context.Context, env Env, s *listen.Series, n int, perr error) *doc.Document {
	e := s.Eps[n]
	d := &doc.Document{Title: e.Title, Lang: "en", Origin: "live"}
	script := ""
	var serr error
	if e.Script != "" {
		script = radioBase + "show/" + e.Script
		if env.Load != nil {
			sctx, cancel := context.WithTimeout(ctx, 25*time.Second)
			page, err := env.Load(sctx, script)
			cancel()
			if err == nil && len(page.Blocks) > 0 {
				d.Blocks, d.Links = page.Blocks, page.Links
			} else if serr = err; serr == nil {
				serr = errors.New("an empty page")
			}
		}
	}
	read := len(d.Blocks) > 0
	key := episodeTarget(s, n)
	d.URL, d.Byline = key, joinNonEmpty(" · ", s.Name, episodeDate(e), listen.Length(e.Secs))
	if n > 0 {
		d.Prev = episodeTarget(s, n-1)
	}
	if n+1 < len(s.Eps) {
		d.Next = episodeTarget(s, n+1)
	}

	// The page's own lines go over the transcript, whose links keep their
	// numbers.
	body := d.Blocks
	d.Blocks = nil
	p := pageBuilder{d}
	playNotice(p, perr)
	line := playLine(p, env, key, "Listen")
	if d.Prev != "" {
		line.Text = append(line.Text, doc.Span{Text: " · "}, doc.Span{Text: "←\u00a0before", Link: p.link(d.Prev, "the one before")})
	}
	if d.Next != "" {
		line.Text = append(line.Text, doc.Span{Text: " · "}, doc.Span{Text: "next\u00a0→", Link: p.link(d.Next, "the next one")})
	}
	p.add(line)
	switch {
	case read && e.Other:
		p.para("Its transcript follows, from another evening the same play was on; the words may differ.", doc.Italic)
	case read:
		p.para("Its transcript follows, to be read along.", doc.Italic)
	case serr != nil:
		p.add(doc.Notice{Kind: "warn", Text: "Its transcript does not open just now: " + serr.Error()})
	default:
		p.para(fmt.Sprintf("From %s (%s): %s. No one has written this one down; it can only be heard.", s.Name, s.Years(), s.What), 0)
	}
	if read {
		p.add(doc.Rule{})
		p.add(body...)
	}
	p.add(doc.Rule{})
	p.para(listenKeysLine, doc.Italic)
	foot := doc.Inline{{Text: "all of " + s.Name, Link: p.link(seriesTarget(s), s.Name)}, {Text: " · "},
		{Text: "Read aloud & old radio", Link: p.link(listenTarget, "the shelf")}, {Text: " · "},
		{Text: "the series at the Internet Archive", Link: p.link(s.Home(), "at the Internet Archive")}}
	if script != "" {
		foot = append(foot, doc.Span{Text: " · "}, doc.Span{Text: "the transcript at Generic Radio", Link: p.link(script, "the transcript")})
	}
	p.add(doc.Paragraph{Text: foot})
	return d
}

// seriesDoc lists a series by year.
func seriesDoc(env Env, s *listen.Series) *doc.Document {
	d := &doc.Document{Title: s.Name, URL: seriesTarget(s), Origin: "local", Lang: "en", Byline: s.Years()}
	p := pageBuilder{d}
	p.para(strings.ToUpper(s.What[:1])+s.What[1:]+".", doc.Italic)
	scripts := 0
	for _, e := range s.Eps {
		if e.Script != "" {
			scripts++
		}
	}
	line := fmt.Sprintf("%d episodes", len(s.Eps))
	if scripts > 0 {
		line += fmt.Sprintf(", %d of them with a transcript to read along (✎)", scripts)
	}
	in := doc.Inline{{Text: line + ". "}}
	if h := hallByKey(listenKey); h != nil {
		for i := range h.from {
			if h.from[i].home == d.URL {
				in = append(in, doc.Span{Text: "A random one", Style: doc.Bold, Link: p.link(listenTarget+"/random?s="+strconv.Itoa(i), "a random one")})
			}
		}
	}
	p.add(doc.Paragraph{Text: in})
	begun := map[string]listen.Mark{}
	for _, m := range listen.Marks(env.DB) {
		begun[m.Key] = m
	}
	var items [][]doc.Block
	year := "-"
	flush := func() {
		if len(items) > 0 {
			p.add(doc.List{Items: items})
			items = nil
		}
	}
	for i, e := range s.Eps {
		if y := e.Date[:min(4, len(e.Date))]; y != year {
			flush()
			year = y
			if y == "" {
				y = "Undated"
			}
			p.heading(y)
		}
		key := episodeTarget(s, i)
		in := doc.Inline{{Text: e.Title, Link: p.link(key, e.Title)}}
		if e.Script != "" {
			in = append(in, doc.Span{Text: " ✎"})
		}
		if t, err := time.Parse("2006-01-02", e.Date); err == nil {
			in = append(in, doc.Span{Text: " — " + t.Format("2 Jan"), Style: doc.Italic})
		}
		if m, ok := begun[key]; ok {
			in = append(in, doc.Span{Text: " · begun, " + markSpan(m), Style: doc.Bold})
		}
		items = append(items, []doc.Block{doc.Paragraph{Text: in}})
	}
	flush()
	p.add(doc.Rule{}, doc.Paragraph{Text: doc.Inline{{Text: "Read aloud & old radio", Link: p.link(listenTarget, "the shelf")}, {Text: " · "},
		{Text: "the series at the Internet Archive", Link: p.link(s.Home(), "at the Internet Archive")}}})
	return d
}

const goingOn = 8 // recordings begun, as the shelf shows them

// listenDoc is the shelf's page.
func listenDoc(env Env) *doc.Document {
	h := hallByKey(listenKey)
	d := &doc.Document{Title: h.name, URL: listenTarget, Origin: "local", Lang: "en"}
	p := pageBuilder{d}
	p.para(h.what+".", doc.Italic)
	p.add(doc.Paragraph{Text: doc.Inline{{Text: "A random recording", Style: doc.Bold, Link: p.link(d.URL+"/random", "a random recording")},
		{Text: " · to look for one: g → listen <words of its title or writer>"}}})
	if ms := listen.Marks(env.DB); len(ms) > 0 {
		p.heading("Go on listening")
		var items [][]doc.Block
		for _, m := range ms[:min(len(ms), goingOn)] {
			items = append(items, []doc.Block{doc.Paragraph{Text: doc.Inline{{Text: "▶ " + m.Title, Style: doc.Bold, Link: p.link(m.Key+"?play", m.Title+": go on")},
				{Text: " — " + joinNonEmpty(" · ", m.By, markSpan(m)), Style: doc.Italic}, {Text: " · "}, {Text: "its page", Link: p.link(m.Key, m.Title)}}}})
		}
		p.add(doc.List{Items: items})
	}
	list := func(heading string, from func(i int, s hallSource) bool) {
		p.heading(heading)
		var items [][]doc.Block
		for i, s := range h.from {
			if !from(i, s) {
				continue
			}
			what := s.what
			if r := seriesOf(s); r != nil {
				what += " (" + joinNonEmpty(", ", r.Years(), strconv.Itoa(len(r.Eps))+" episodes") + ")"
			}
			items = append(items, []doc.Block{doc.Paragraph{Text: doc.Inline{{Text: s.name, Style: doc.Bold, Link: p.link(s.home, s.name)},
				{Text: " — " + what, Style: doc.Italic}, {Text: " · "},
				{Text: "a random one", Link: p.link(d.URL+"/random?s="+strconv.Itoa(i), s.name+": a random one")}}}})
		}
		p.add(doc.List{Items: items})
	}
	list("Books read aloud", func(_ int, s hallSource) bool { return seriesOf(s) == nil })
	for _, k := range listen.Kinds {
		list("Radio: "+strings.ToLower(k[:1])+k[1:], func(_ int, s hallSource) bool { r := seriesOf(s); return r != nil && r.Kind == k })
	}
	p.para(listenKeysLine+" The recordings are played from LibriVox's and the Internet Archive's own pages; W5F keeps none.", doc.Italic)
	return d
}

func seriesOf(s hallSource) *listen.Series {
	key, ok := strings.CutPrefix(s.home, listenTarget+"/radio/")
	if !ok {
		return nil
	}
	return listen.SeriesByKey(key)
}

const hitsMost = 60

// listenFindDoc lists the recordings the words find: radio out of W5F's own
// list, books from the Archive's.
func listenFindDoc(ctx context.Context, env Env, words string) (*doc.Document, error) {
	if words == "" {
		return listenDoc(env), nil
	}
	d := &doc.Document{Title: "Recordings: " + words, URL: ListenFind(words), Origin: "live", Lang: "en"}
	p := pageBuilder{d}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	books, n, err := listen.Find(ctx, env.Fetcher, words)
	hits := listen.FindRadio(words)
	if err != nil {
		p.add(doc.Notice{Kind: "warn", Text: "Books could not be looked for: " + err.Error()})
	}
	if len(books) > 0 {
		p.heading("Books read aloud")
		var items [][]doc.Block
		for _, b := range books {
			items = append(items, []doc.Block{doc.Paragraph{Text: doc.Inline{{Text: b.Title, Style: doc.Bold, Link: p.link(bookTarget(b.ID), b.Title)},
				{Text: " — " + joinNonEmpty(" · ", b.By, b.Length), Style: doc.Italic}}}})
		}
		p.add(doc.List{Items: items})
		if n > len(books) {
			p.para(fmt.Sprintf("The %d most heard of %d; more words narrow them.", len(books), n), doc.Italic)
		}
	}
	if len(hits) > 0 {
		p.heading("Old radio")
		var items [][]doc.Block
		for _, x := range hits[:min(len(hits), hitsMost)] {
			e := x.Series.Eps[x.N]
			in := doc.Inline{{Text: e.Title, Style: doc.Bold, Link: p.link(episodeTarget(x.Series, x.N), e.Title)}}
			if e.Script != "" {
				in = append(in, doc.Span{Text: " ✎"})
			}
			in = append(in, doc.Span{Text: " — " + joinNonEmpty(" · ", x.Series.Name, episodeDate(e)), Style: doc.Italic})
			items = append(items, []doc.Block{doc.Paragraph{Text: in}})
		}
		p.add(doc.List{Items: items})
		if len(hits) > hitsMost {
			p.para(fmt.Sprintf("The first %d of %d.", hitsMost, len(hits)), doc.Italic)
		}
	}
	if len(books)+len(hits) == 0 && err == nil {
		p.para("Nothing here is called that.", 0)
	}
	p.add(doc.Paragraph{Text: doc.Inline{{Text: "Read aloud & old radio", Link: p.link(listenTarget, "the shelf")}}})
	return d, nil
}

// judgeRecording: a recording's page is whole when it plays; it is heard,
// not read, so its words are not counted.
func judgeRecording(d *doc.Document) Verdict {
	m := measure(d.Blocks)
	v := Verdict{Words: m.prose + m.listWords, Paras: len(m.paras), First: m.first}
	for _, l := range d.Links {
		if strings.HasPrefix(l.Href, listenTarget+"/") && strings.Contains(l.Href, "?play") {
			return v
		}
	}
	v.Reasons = append(v.Reasons, whyNoRecording)
	return v
}
