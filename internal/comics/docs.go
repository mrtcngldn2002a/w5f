package comics

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"w5f/internal/comics/suwayomi"
	"w5f/internal/doc"
	"w5f/internal/smallweb"
	"w5f/internal/store"
)

// Env is what the Comics pages need.
type Env struct {
	DB     *store.DB
	Root   string
	Server suwayomi.Server
	// View opens the viewer: a local comic file, or a Suwayomi chapter.
	View func(v ViewRequest) error
}

// ViewRequest is one thing to read in the viewer.
type ViewRequest struct {
	Path      string // a local file or folder (with ComicID for progress)
	ComicID   int64
	ChapterID int    // a Suwayomi chapter, read through the server
	Web       string // a web comic (its key), read from its site
	Page      int    // the page of it to begin at
	Title     string // for messages
}

func (e Env) client() *suwayomi.Client { return e.Server.Client() }

// AutoStart starts Suwayomi in the background when the Comics page opens;
// the interactive reader turns it on (one-shot commands would exit and leave
// a half-started server behind).
var AutoStart = false

// The server W5F started (stopped again by Shutdown).
var (
	serverMu      sync.Mutex
	serverStarted bool
	serverStartOp bool
	serverErr     error
)

// startInBackground starts Suwayomi once without waiting for it.
func (e Env) startInBackground() {
	serverMu.Lock()
	defer serverMu.Unlock()
	if serverStartOp {
		return
	}
	serverStartOp, serverErr = true, nil
	go func() {
		started, err := e.Server.Start(context.Background(), 90*time.Second)
		serverMu.Lock()
		serverStarted = serverStarted || started
		serverStartOp, serverErr = false, err
		serverMu.Unlock()
	}()
}

// ensureServer waits for the server, starting it when needed.
func (e Env) ensureServer(ctx context.Context) error {
	if e.Server.Running(ctx) {
		return nil
	}
	if e.Server.Jar() == "" {
		return errors.New("Suwayomi is not installed: run w5f comics server install")
	}
	started, err := e.Server.Start(ctx, 90*time.Second)
	serverMu.Lock()
	serverStarted = serverStarted || started
	serverMu.Unlock()
	return err
}

// Shutdown stops the Suwayomi server if W5F started it, also one still
// starting (its pid is written as soon as it is launched).
func Shutdown(s suwayomi.Server) {
	serverMu.Lock()
	started, starting := serverStarted, serverStartOp
	serverStarted = false
	serverMu.Unlock()
	if starting {
		// Give a start in progress the moment it needs to launch the
		// server and write its pid.
		time.Sleep(2 * time.Second)
	}
	if started || starting {
		_ = s.Stop()
	}
}

// IsTarget reports the Comics pages.
func IsTarget(t string) bool { return t == "w5f:comics" || strings.HasPrefix(t, "w5f:comics/") }

// page builds a document with links added in reading order.
type page struct{ d *doc.Document }

func newPage(title, target string) *page {
	return &page{&doc.Document{Title: title, URL: target, Origin: "local", Lang: "en"}}
}

func (p *page) link(href, text string) int {
	p.d.Links = append(p.d.Links, doc.Link{Href: href, Text: text})
	return len(p.d.Links)
}
func (p *page) heading(t string) {
	p.d.Blocks = append(p.d.Blocks, doc.Heading{Level: 2, Text: doc.Inline{{Text: t}}})
}
func (p *page) para(in doc.Inline) { p.d.Blocks = append(p.d.Blocks, doc.Paragraph{Text: in}) }
func (p *page) note(kind, t string) {
	p.d.Blocks = append(p.d.Blocks, doc.Notice{Kind: kind, Text: t})
}
func (p *page) list(items []doc.Inline) {
	var l [][]doc.Block
	for _, it := range items {
		l = append(l, []doc.Block{doc.Paragraph{Text: it}})
	}
	if len(l) > 0 {
		p.d.Blocks = append(p.d.Blocks, doc.List{Items: l})
	}
}
func (p *page) a(href, text string) doc.Span { return doc.Span{Text: text, Link: p.link(href, text)} }

func dim(t string) doc.Span { return doc.Span{Text: t, Style: doc.Italic} }

// Route builds a Comics page (and performs its action, for action links).
// A server that asks W5F to sign in gets a page that asks for the account.
func Route(ctx context.Context, target string, env Env) (*doc.Document, error) {
	d, err := route(ctx, target, env)
	if errors.Is(err, suwayomi.ErrUnauthorized) {
		return unauthorizedDoc(), nil
	}
	return d, err
}

func route(ctx context.Context, target string, env Env) (*doc.Document, error) {
	path, query := target, url.Values{}
	if i := strings.Index(target, "?"); i >= 0 {
		path, query = target[:i], parseQuery(target[i+1:])
	}
	parts := strings.Split(strings.TrimPrefix(strings.TrimPrefix(path, "w5f:comics"), "/"), "/")
	switch parts[0] {
	case "":
		return home(ctx, env)
	case "library":
		return libraryDoc(env)
	case "series":
		return seriesDoc(env, query.Get("name"))
	case "open", "mark":
		id, err := strconv.ParseInt(at(parts, 1), 10, 64)
		if err != nil {
			return nil, errors.New("bad comic address")
		}
		c, err := env.DB.Comic(id)
		if err != nil {
			return nil, err
		}
		if parts[0] == "mark" {
			_ = env.DB.SetComicFinished(id, !c.Finished)
			return seriesDoc(env, c.Series)
		}
		return viewed(env, ViewRequest{Path: c.Path, ComicID: c.ID, Title: c.Title}, "w5f:comics/series?"+url.Values{"name": {c.Series}}.Encode())
	case "web":
		return webRoute(env, at(parts, 1), at(parts, 2))
	case "server":
		return serverDoc(ctx, env, at(parts, 1))
	}
	// Everything below talks to Suwayomi.
	if err := env.ensureServer(ctx); err != nil {
		return nil, err
	}
	c := env.client()
	switch parts[0] {
	case "settings":
		notice := ""
		if ch := query.Get("changed"); ch == "auth" {
			notice = "Authentication changed; W5F signs in with the new account."
		} else if ch != "" {
			notice = label(ch) + " saved."
		}
		switch g := at(parts, 1); g {
		case "":
			return settingsHome(ctx, env, notice)
		case "set":
			return setSetting(ctx, env, query.Get("n"), query.Get("v"), query.Get("g"))
		default:
			return settingsGroup(ctx, env, g, notice)
		}
	case "following":
		return followingDoc(ctx, c)
	case "update":
		if err := c.UpdateLibrary(ctx); err != nil {
			return nil, err
		}
		d, err := followingDoc(ctx, c)
		if err == nil {
			d.Blocks = append([]doc.Block{doc.Notice{Kind: "info", Text: "Checking every followed series for new chapters. Reload (ctrl+r) in a minute to see them."}}, d.Blocks...)
		}
		return d, err
	case "manga":
		id, err := strconv.Atoi(at(parts, 1))
		if err != nil {
			return nil, errors.New("bad series address")
		}
		d, err := mangaRoute(ctx, c, id, at(parts, 2))
		if err != nil {
			// What the source said, and the series' own page to look at.
			m, _, _ := c.Manga(ctx, id, false)
			return failedDoc(target, firstOf(m.Title, "Series"), err, m.RealURL, "w5f:comics/following"), nil
		}
		return d, nil
	case "chapter":
		id, err := strconv.Atoi(at(parts, 1))
		if err != nil {
			return nil, errors.New("bad chapter address")
		}
		return chapterRoute(ctx, env, c, id, at(parts, 2), query.Get("manga"))
	case "sources":
		return sourcesDoc(ctx, env, c, query.Get("lang"))
	case "source":
		switch at(parts, 2) {
		case "settings":
			return sourceSettingsDoc(ctx, c, at(parts, 1), "")
		case "pref":
			return setSourcePref(ctx, c, at(parts, 1), query)
		}
		pg, _ := strconv.Atoi(query.Get("page"))
		return browseOrFail(ctx, c, target, at(parts, 1), strings.ToUpper(query.Get("type")), "", max(pg, 1))
	case "search":
		pg, _ := strconv.Atoi(query.Get("page"))
		return browseOrFail(ctx, c, target, at(parts, 1), "SEARCH", query.Get("q"), max(pg, 1))
	case "webview":
		return webviewDoc(ctx, env, query.Get("u"), query.Get("back"))
	case "downloads":
		return downloadsDoc(ctx, c)
	case "extensions":
		return extensionsDoc(ctx, env, c, at(parts, 1) == "refresh", "", query.Get("lang"))
	case "extension":
		action := at(parts, 2)
		msg := fmt.Sprintf("%s: %s done.", at(parts, 1), action)
		if err := c.SetExtension(ctx, at(parts, 1), action); err != nil {
			msg = err.Error()
		}
		return extensionsDoc(ctx, env, c, false, msg, "")
	case "repo":
		u := query.Get("url")
		var err error
		switch at(parts, 1) {
		case "add":
			err = c.AddStore(ctx, u)
		case "remove":
			err = c.RemoveStore(ctx, u)
		}
		msg := "Repository list changed."
		if err != nil {
			msg = err.Error()
		}
		if query.Get("back") == "settings" {
			return settingsGroup(ctx, env, "extension", msg)
		}
		return extensionsDoc(ctx, env, c, err == nil, msg, "")
	}
	return nil, errors.New("unknown comics address: " + target)
}

func at(p []string, i int) string {
	if i < len(p) {
		return p[i]
	}
	return ""
}

func parseQuery(s string) url.Values {
	q, _ := url.ParseQuery(s)
	return q
}

func viewed(env Env, v ViewRequest, back string) (*doc.Document, error) {
	p := newPage(v.Title, "")
	if env.View == nil {
		return nil, errors.New("no viewer")
	}
	if err := env.View(v); err != nil {
		p.note("warn", err.Error())
	} else {
		p.note("info", "Opened in the viewer. Close it (q) to come back here; your page is kept.")
	}
	p.para(doc.Inline{p.a(back, "← back")})
	return p.d, nil
}

// home: continue reading, the local library, and Suwayomi's side.
// home is The Picture Vault: what is being read and the local shelf on the
// left, the Suwayomi server on the right.
func home(ctx context.Context, env Env) (*doc.Document, error) {
	p := newPage("The Picture Vault", "w5f:comics")
	n, scanErr := Scan(env.DB, env.Root)
	p.d.Meta = []doc.KV{{Key: "local", Value: strconv.Itoa(n)}}
	if scanErr != nil {
		p.note("warn", "Comics folder: "+scanErr.Error())
	}
	// Each column is drawn on the page in turn, then lifted off it.
	start := len(p.d.Blocks)
	lift := func() []doc.Block {
		bs := append([]doc.Block(nil), p.d.Blocks[start:]...)
		p.d.Blocks = p.d.Blocks[:start]
		return bs
	}
	if recent, _ := env.DB.RecentComics(5); len(recent) > 0 {
		p.heading("Continue")
		var items []doc.Inline
		for _, c := range recent {
			items = append(items, doc.Inline{p.a(fmt.Sprintf("w5f:comics/open/%d", c.ID), c.Series+" · "+c.Title), dim("  " + progress(c))})
		}
		p.list(items)
	}
	p.heading("Library")
	series, _ := env.DB.ComicSeriesList()
	if len(series) == 0 {
		p.para(doc.Inline{dim("Put CBZ files or image folders in " + env.Root + " (one folder per series).")})
	} else {
		var items []doc.Inline
		for i, s := range series {
			if i == 12 {
				items = append(items, doc.Inline{p.a("w5f:comics/library", fmt.Sprintf("… all %d series", len(series)))})
				break
			}
			items = append(items, seriesItem(p, s))
		}
		p.list(items)
	}
	p.heading("On the web")
	p.para(doc.Inline{p.a("w5f:halls/webcomics", "Web comics"), dim("  — xkcd, Gunnerkrigg Court and three more, on the Open Shelves")})
	left := lift()

	p.heading("Following (Suwayomi)")
	switch {
	case env.Server.Running(ctx):
		p.list([]doc.Inline{
			{p.a("w5f:comics/following", "Followed series"), dim("  — new chapters, downloads")},
			{p.a("w5f:comics/sources", "Sources"), dim("  — browse and search what your extensions offer")},
			{p.a("w5f:comics/downloads", "Downloads")},
			{p.a("w5f:comics/extensions", "Extensions and repositories")},
			{p.a("w5f:comics/settings", "Server settings"), dim("  — Suwayomi " + firstOf(env.Server.Version(), "") + " · "), p.a("w5f:comics/server/check", "check for an update")},
			{p.a("w5f:comics/server/stop", "Stop Suwayomi"), dim("  (it stops by itself when W5F closes)")},
		})
	case env.Server.Jar() == "":
		p.para(doc.Inline{dim("Suwayomi is not installed. Install it with "), {Text: "w5f comics server install", Style: doc.Code}, dim(" (Java 21 needed).")})
	case !AutoStart:
		p.para(doc.Inline{dim("Suwayomi is not running. "), p.a("w5f:comics/server/start", "▶ start it"), dim(" (about 15 seconds) · "),
			p.a("w5f:comics/server/check", "check for an update")})
	default:
		env.startInBackground()
		serverMu.Lock()
		lastErr := serverErr
		serverMu.Unlock()
		if lastErr != nil {
			p.note("warn", "Suwayomi did not start: "+lastErr.Error())
		}
		p.para(doc.Inline{dim("Suwayomi is starting (about 15 seconds). "), p.a("w5f:comics/following", "Open the followed series"), dim(" — it waits until the server answers.")})
	}
	right := lift()
	p.d.Blocks = append(p.d.Blocks, doc.Columns{Cols: [][]doc.Block{left, right}})
	return p.d, nil
}

func seriesItem(p *page, s store.ComicSeries) doc.Inline {
	state := fmt.Sprintf("  %d issues", s.Issues)
	if s.Unread > 0 && s.Unread < s.Issues {
		state += fmt.Sprintf(" · %d unread", s.Unread)
	} else if s.Unread == 0 {
		state += " · read"
	}
	return doc.Inline{p.a("w5f:comics/series?"+url.Values{"name": {s.Name}}.Encode(), s.Name), dim(state)}
}

func progress(c store.Comic) string {
	switch {
	case c.Finished:
		return "read"
	case c.Opened.IsZero():
		return "new"
	case c.Pages > 0:
		return fmt.Sprintf("page %d/%d", c.Page+1, c.Pages)
	}
	return "opened"
}

func libraryDoc(env Env) (*doc.Document, error) {
	p := newPage("Comics library", "w5f:comics/library")
	series, err := env.DB.ComicSeriesList()
	if err != nil {
		return nil, err
	}
	var items []doc.Inline
	for _, s := range series {
		items = append(items, seriesItem(p, s))
	}
	p.list(items)
	return p.d, nil
}

func seriesDoc(env Env, name string) (*doc.Document, error) {
	p := newPage(name, "w5f:comics/series?"+url.Values{"name": {name}}.Encode())
	issues, err := env.DB.ComicsInSeries(name)
	if err != nil {
		return nil, err
	}
	if len(issues) == 0 {
		p.note("info", "Nothing in this series (the files may have moved).")
	}
	var items []doc.Inline
	for _, c := range issues {
		label := c.Title
		if c.Number > 0 && !strings.Contains(c.Title, strconv.FormatFloat(c.Number, 'f', -1, 64)) {
			label = "#" + strconv.FormatFloat(c.Number, 'f', -1, 64) + " " + label
		}
		mark := "mark read"
		if c.Finished {
			mark = "mark unread"
		}
		items = append(items, doc.Inline{p.a(fmt.Sprintf("w5f:comics/open/%d", c.ID), label), dim("  " + progress(c) + "  "),
			p.a(fmt.Sprintf("w5f:comics/mark/%d", c.ID), mark)})
	}
	p.list(items)
	p.para(doc.Inline{p.a("w5f:comics", "← Comics")})
	return p.d, nil
}

func serverDoc(ctx context.Context, env Env, action string) (*doc.Document, error) {
	switch action {
	case "check":
		return updateCheck(ctx, env)
	case "update":
		return updateServer(ctx, env)
	case "restart":
		if err := env.Server.Restart(ctx); err != nil {
			return nil, err
		}
		serverMu.Lock()
		serverStarted = true
		serverMu.Unlock()
		return settingsHome(ctx, env, "Suwayomi restarted.")
	case "start":
		if err := env.ensureServer(ctx); err != nil {
			return nil, err
		}
	case "stop":
		Shutdown(env.Server)
		_ = env.Server.Stop()
	}
	return home(ctx, env)
}

func followingDoc(ctx context.Context, c *suwayomi.Client) (*doc.Document, error) {
	p := newPage("Following", "w5f:comics/following")
	lib, err := c.Library(ctx)
	if err != nil {
		return nil, err
	}
	p.para(doc.Inline{p.a("w5f:comics/update", "↻ check all for new chapters"), dim("   "), p.a("w5f:comics/sources", "find more in Sources")})
	if len(lib) == 0 {
		p.note("info", "You follow nothing yet: open a series from Sources and choose follow.")
	}
	var items []doc.Inline
	for _, m := range lib {
		state := "  " + m.SourceName()
		if m.UnreadCount > 0 {
			state += fmt.Sprintf(" · %d unread", m.UnreadCount)
		}
		if m.DownloadCount > 0 {
			state += fmt.Sprintf(" · %d downloaded", m.DownloadCount)
		}
		items = append(items, doc.Inline{p.a(fmt.Sprintf("w5f:comics/manga/%d", m.ID), m.Title), dim(state)})
	}
	p.list(items)
	return p.d, nil
}

func mangaRoute(ctx context.Context, c *suwayomi.Client, id int, action string) (*doc.Document, error) {
	var notice string
	refresh := false
	switch action {
	case "follow", "unfollow":
		if err := c.Follow(ctx, []int{id}, action == "follow"); err != nil {
			return nil, err
		}
		refresh = action == "follow"
	case "refresh":
		refresh = true
	case "download-unread":
		_, chs, err := c.Manga(ctx, id, false)
		if err != nil {
			return nil, err
		}
		var ids []int
		for _, ch := range chs {
			if !ch.IsRead && !ch.IsDownloaded {
				ids = append(ids, ch.ID)
			}
		}
		if len(ids) == 0 {
			notice = "Every unread chapter is downloaded already."
		} else if err := c.Download(ctx, ids); err != nil {
			return nil, err
		} else {
			notice = fmt.Sprintf("%d chapters queued for download (as CBZ, into your Comics folder).", len(ids))
		}
	}
	m, chs, err := c.Manga(ctx, id, refresh)
	if err != nil {
		return nil, err
	}
	if len(chs) == 0 && !refresh {
		m, chs, err = c.Manga(ctx, id, true) // never fetched yet
		if err != nil {
			return nil, err
		}
	}
	p := newPage(m.Title, fmt.Sprintf("w5f:comics/manga/%d", id))
	p.d.Meta = []doc.KV{{Key: "source", Value: m.SourceName()}, {Key: "status", Value: strings.ToLower(strings.ReplaceAll(m.Status, "_", " "))}}
	if m.Author != "" {
		p.d.Meta = append(p.d.Meta, doc.KV{Key: "by", Value: m.Author})
	}
	if notice != "" {
		p.note("info", notice)
	}
	follow := doc.Span{}
	if m.InLibrary {
		follow = p.a(fmt.Sprintf("w5f:comics/manga/%d/unfollow", id), "unfollow")
	} else {
		follow = p.a(fmt.Sprintf("w5f:comics/manga/%d/follow", id), "* follow")
	}
	actions := doc.Inline{follow, dim("   "), p.a(fmt.Sprintf("w5f:comics/manga/%d/refresh", id), "↻ refresh")}
	actions = append(actions, webviewLink(p, m.RealURL, fmt.Sprintf("w5f:comics/manga/%d", id))...)
	if m.SourceName() != "Local source" { // its chapters are files already
		actions = append(actions, dim("   "), p.a(fmt.Sprintf("w5f:comics/manga/%d/download-unread", id), "download unread"))
	}
	p.para(actions)
	if d := strings.TrimSpace(m.Description); d != "" {
		p.para(doc.Inline{{Text: d}})
	}
	p.heading(fmt.Sprintf("Chapters (%d)", len(chs)))
	var items []doc.Inline
	for _, ch := range chs {
		state := ""
		switch {
		case ch.IsRead:
			state = "read"
		case ch.LastPageRead > 0:
			state = fmt.Sprintf("page %d", ch.LastPageRead+1)
		}
		if ch.IsDownloaded {
			state = strings.TrimPrefix(state+" · downloaded", " · ")
		}
		if t := ch.Uploaded(); !t.IsZero() {
			state = strings.TrimPrefix(state+" · "+t.Format("2006-01-02"), " · ")
		}
		in := doc.Inline{p.a(fmt.Sprintf("w5f:comics/chapter/%d/read?manga=%d", ch.ID, id), ch.Name)}
		if state != "" {
			in = append(in, dim("  "+state))
		}
		if !ch.IsDownloaded && m.SourceName() != "Local source" {
			in = append(in, dim("  "), p.a(fmt.Sprintf("w5f:comics/chapter/%d/download?manga=%d", ch.ID, id), "download"))
		}
		if strings.HasPrefix(ch.RealURL, "http") {
			in = append(in, dim(" · "), p.a(webviewHref(ch.RealURL, fmt.Sprintf("w5f:comics/manga/%d", id)), "web"))
		}
		items = append(items, in)
	}
	p.list(items)
	return p.d, nil
}

func chapterRoute(ctx context.Context, env Env, c *suwayomi.Client, id int, action, manga string) (*doc.Document, error) {
	back := "w5f:comics/following"
	if manga != "" {
		back = "w5f:comics/manga/" + manga
	}
	mid, _ := strconv.Atoi(manga)
	switch action {
	case "download":
		if err := c.Download(ctx, []int{id}); err != nil {
			return nil, err
		}
		if mid > 0 {
			d, err := mangaRoute(ctx, c, mid, "")
			if err == nil {
				d.Blocks = append([]doc.Block{doc.Notice{Kind: "info", Text: "Chapter queued for download."}}, d.Blocks...)
			}
			return d, err
		}
		return downloadsDoc(ctx, c)
	case "read":
		return viewed(env, ViewRequest{ChapterID: id, Title: "Chapter"}, back)
	}
	return nil, errors.New("unknown chapter action")
}

func sourcesDoc(ctx context.Context, env Env, c *suwayomi.Client, lang string) (*doc.Document, error) {
	lang = chosenLang(env, lang)
	p := newPage("Sources", "w5f:comics/sources?lang="+url.QueryEscape(lang))
	srcs, err := c.Sources(ctx)
	if err != nil {
		return nil, err
	}
	p.para(doc.Inline{dim("Sources come from the extensions you install ("), p.a("w5f:comics/extensions", "Extensions"),
		dim("). The Local source reads your own files in " + "Comics/Local" + ".")})
	counts := map[string]int{}
	for _, s := range srcs {
		if s.ID != suwayomi.LocalSource {
			counts[s.Lang]++
		}
	}
	langBar(p, counts, lang, "w5f:comics/sources")
	var items []doc.Inline
	hidden := 0
	for _, s := range srcs {
		// The Local source (your files) and all-language sources always show.
		if lang != "any" && s.ID != suwayomi.LocalSource && s.Lang != lang && s.Lang != "all" && s.Lang != "multi" {
			hidden++
			continue
		}
		in := doc.Inline{{Text: s.DisplayName, Style: doc.Bold}, dim("  "),
			p.a(fmt.Sprintf("w5f:comics/source/%s?type=POPULAR", s.ID), "popular")}
		if s.SupportsLatest {
			in = append(in, dim(" · "), p.a(fmt.Sprintf("w5f:comics/source/%s?type=LATEST", s.ID), "latest"))
		}
		in = append(in, dim(" · "), p.a(SearchPage(s.ID, s.DisplayName), "search"))
		if s.ID != suwayomi.LocalSource {
			in = append(in, dim(" · "), p.a(sourceSettingsHref(s.ID), "settings"))
		}
		if strings.HasPrefix(s.HomeURL, "http") {
			in = append(in, dim(" · "), p.a(webviewHref(s.HomeURL, "w5f:comics/sources"), "web"))
		}
		if s.ContentWarning == "NSFW" {
			in = append(in, dim("  (adult)"))
		}
		items = append(items, in)
	}
	p.list(items)
	if hidden > 0 {
		p.para(doc.Inline{dim(fmt.Sprintf("%d more in other languages — ", hidden)), p.a("w5f:comics/sources?lang=any", "show every language")})
	}
	return p.d, nil
}

// SearchPage is the input page that searches a source: enter, type, and the
// answer goes to w5f:comics/search/<source>?q=<text>.
func SearchPage(sourceID, name string) string {
	return smallweb.WebSearchPage("w5f:comics/search/"+sourceID, "q", "Search "+name+":")
}

// browseOrFail is a source's list, or what went wrong with the source's
// site to look at in the WebView.
func browseOrFail(ctx context.Context, c *suwayomi.Client, self, source, kind, query string, pg int) (*doc.Document, error) {
	home := sourceHome(ctx, c, source)
	d, err := browseDoc(ctx, c, source, kind, query, pg, home)
	if err != nil && !strings.Contains(err.Error(), "nothing to search for") {
		return failedDoc(self, "Source", err, home, "w5f:comics/sources"), nil
	}
	return d, err
}

func browseDoc(ctx context.Context, c *suwayomi.Client, source, kind, query string, pg int, home string) (*doc.Document, error) {
	if kind == "" {
		kind = "POPULAR"
	}
	if kind == "SEARCH" && strings.TrimSpace(query) == "" {
		return nil, errors.New("nothing to search for")
	}
	mangas, next, err := c.Browse(ctx, source, kind, query, pg)
	if err != nil {
		return nil, err
	}
	title := map[string]string{"POPULAR": "Popular", "LATEST": "Latest"}[kind]
	if kind == "SEARCH" {
		title = "Search: " + query
	}
	self := func(n int) string {
		if kind == "SEARCH" {
			return fmt.Sprintf("w5f:comics/search/%s?%s", source, url.Values{"q": {query}, "page": {strconv.Itoa(n)}}.Encode())
		}
		return fmt.Sprintf("w5f:comics/source/%s?type=%s&page=%d", source, kind, n)
	}
	p := newPage(title, self(pg))
	if w := webviewLink(p, home, self(pg)); w != nil {
		p.para(append(doc.Inline{dim("The site:")}, w...))
	}
	if len(mangas) == 0 {
		p.note("info", "Nothing found.")
	}
	var items []doc.Inline
	for _, m := range mangas {
		in := doc.Inline{p.a(fmt.Sprintf("w5f:comics/manga/%d", m.ID), m.Title)}
		if m.InLibrary {
			in = append(in, dim("  * following"))
		}
		items = append(items, in)
	}
	p.list(items)
	if next {
		p.d.Next = self(pg + 1)
		p.para(doc.Inline{p.a(self(pg+1), "next page →")})
	}
	return p.d, nil
}

func downloadsDoc(ctx context.Context, c *suwayomi.Client) (*doc.Document, error) {
	p := newPage("Downloads", "w5f:comics/downloads")
	running, queue, err := c.Downloads(ctx)
	if err != nil {
		return nil, err
	}
	state := "stopped"
	if running {
		state = "running"
	}
	p.d.Meta = []doc.KV{{Key: "downloader", Value: state}}
	if len(queue) == 0 {
		p.note("info", "Nothing is waiting. Downloaded chapters are in your Comics folder and in the Library.")
	}
	var items []doc.Inline
	for _, d := range queue {
		items = append(items, doc.Inline{p.a(fmt.Sprintf("w5f:comics/manga/%d", d.Manga.ID), d.Manga.Title), {Text: " · " + d.Chapter.Name},
			dim(fmt.Sprintf("  %s %d%%", strings.ToLower(d.State), int(d.Progress*100)))})
	}
	p.list(items)
	p.para(doc.Inline{dim("Reload (ctrl+r) to follow the progress.")})
	return p.d, nil
}

// RepoPage is the input page that adds an extension repository by its index
// address.
func RepoPage() string {
	return smallweb.WebSearchPage("w5f:comics/repo/add", "url",
		"Address of the repository's index (usually ending in index.min.json or repo.json). Only add repositories you trust.")
}

// langNames names the language codes extensions use.
var langNames = map[string]string{"en": "English", "all": "all languages", "multi": "several languages", "ja": "Japanese",
	"ko": "Korean", "zh": "Chinese", "zh-Hans": "Chinese (simplified)", "zh-Hant": "Chinese (traditional)", "es": "Spanish",
	"es-419": "Spanish (Latin America)", "pt": "Portuguese", "pt-BR": "Portuguese (Brazil)", "fr": "French", "de": "German",
	"it": "Italian", "ru": "Russian", "tr": "Turkish", "id": "Indonesian", "vi": "Vietnamese", "th": "Thai", "ar": "Arabic",
	"pl": "Polish", "uk": "Ukrainian", "bg": "Bulgarian", "bn": "Bengali", "cs": "Czech", "da": "Danish", "el": "Greek",
	"fa": "Persian", "fi": "Finnish", "fil": "Filipino", "he": "Hebrew", "hi": "Hindi", "hu": "Hungarian", "lv": "Latvian",
	"ms": "Malay", "nl": "Dutch", "no": "Norwegian", "ro": "Romanian", "sk": "Slovak", "sl": "Slovenian", "sq": "Albanian",
	"sv": "Swedish", "ta": "Tamil", "ur": "Urdu"}

func langName(code string) string {
	if n, ok := langNames[code]; ok {
		return n
	}
	return code
}

const langKey = "comics:lang" // one language choice for Extensions and Sources

// chosenLang records a language picked on a page (lang != ""), or returns
// the one chosen before; English until something else is picked.
func chosenLang(env Env, lang string) string {
	if lang != "" {
		_ = env.DB.Set(langKey, lang)
		return lang
	}
	if l := env.DB.Get(langKey); l != "" {
		return l
	}
	return "en"
}

// langBar is the "Language: English (12) · Japanese (3) · every language"
// line; it is shown only when there is more than one language to choose.
func langBar(p *page, counts map[string]int, lang, base string) {
	langs := make([]string, 0, len(counts))
	for l := range counts {
		if l != "all" && l != "multi" && l != "" {
			langs = append(langs, l)
		}
	}
	if len(langs) < 2 && (len(langs) == 0 || langs[0] == lang) {
		return
	}
	sort.Slice(langs, func(i, j int) bool {
		if (langs[i] == "en") != (langs[j] == "en") {
			return langs[i] == "en"
		}
		return langName(langs[i]) < langName(langs[j])
	})
	bar := doc.Inline{dim("Language: ")}
	for _, l := range append(langs, "any") {
		label := langName(l)
		if l == "any" {
			label = "every language"
		} else {
			label += fmt.Sprintf(" (%d)", counts[l])
		}
		if l == lang {
			bar = append(bar, doc.Span{Text: label, Style: doc.Bold})
		} else {
			bar = append(bar, p.a(base+"?lang="+url.QueryEscape(l), label))
		}
		bar = append(bar, dim("  "))
	}
	p.para(bar)
}

// shownExtension: the chosen language, extensions for every language, and
// whatever is installed.
func shownExtension(e suwayomi.Extension, lang string) bool {
	return lang == "any" || e.IsInstalled || e.Lang == lang || e.Lang == "all" || e.Lang == "multi"
}

func extensionsDoc(ctx context.Context, env Env, c *suwayomi.Client, refresh bool, msg, lang string) (*doc.Document, error) {
	lang = chosenLang(env, lang)
	p := newPage("Extensions", "w5f:comics/extensions?lang="+url.QueryEscape(lang))
	exts, stores, err := c.Extensions(ctx, refresh || msg != "")
	if err != nil {
		return nil, err
	}
	if msg != "" {
		p.note("info", msg)
	}
	p.para(doc.Inline{dim("W5F comes with no repositories. The ones you add, and what you install from them, are your choice — "),
		dim("mind the rights of what a source offers.")})
	p.heading("Repositories")
	var repos []doc.Inline
	for _, s := range stores {
		repos = append(repos, doc.Inline{{Text: s.Name + "  "}, dim(s.IndexURL + "  "),
			p.a("w5f:comics/repo/remove?"+url.Values{"url": {s.IndexURL}}.Encode(), "remove")})
	}
	p.list(repos)
	p.para(doc.Inline{p.a(RepoPage(), "+ add a repository"), dim("   "), p.a("w5f:comics/extensions/refresh", "↻ refresh lists")})
	p.heading("Extensions")
	if len(exts) == 0 {
		p.note("info", "No extensions listed: add a repository first.")
	}
	counts := map[string]int{}
	for _, e := range exts {
		counts[e.Lang]++
	}
	langBar(p, counts, lang, "w5f:comics/extensions")
	var items []doc.Inline
	hidden := 0
	for _, e := range exts {
		if !shownExtension(e, lang) {
			hidden++
			continue
		}
		in := doc.Inline{{Text: e.Name, Style: doc.Bold}, dim(fmt.Sprintf("  %s %s  ", e.Lang, e.VersionName))}
		switch {
		case e.IsInstalled && e.HasUpdate:
			in = append(in, p.a("w5f:comics/extension/"+e.PkgName+"/update", "update"), dim(" · "))
			fallthrough
		case e.IsInstalled:
			in = append(in, p.a("w5f:comics/extension/"+e.PkgName+"/uninstall", "uninstall"))
		default:
			in = append(in, p.a("w5f:comics/extension/"+e.PkgName+"/install", "install"))
		}
		if e.ContentWarning == "NSFW" {
			in = append(in, dim("  (adult)"))
		}
		if e.IsObsolete {
			in = append(in, dim("  (obsolete)"))
		}
		items = append(items, in)
	}
	p.list(items)
	if hidden > 0 {
		p.para(doc.Inline{dim(fmt.Sprintf("%d more in other languages — ", hidden)), p.a("w5f:comics/extensions?lang=any", "show every language")})
	}
	return p.d, nil
}
