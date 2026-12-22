package htmlconv

import (
	"bytes"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"w5f/internal/doc"
)

// The scripts of IMSDb are typewritten pages: what a line is, a scene, a
// name, a speech or what happens, is told by how far in it begins. Read as
// an article they run together into one paragraph, so they have a reader of
// their own.

// IsFilm tells a script on IMSDb (not the page about it).
func IsFilm(u *url.URL) bool {
	return u != nil && strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") == "imsdb.com" &&
		(strings.HasPrefix(u.Path, "/scripts/") || strings.HasPrefix(u.Path, "/transcripts/")) && strings.HasSuffix(u.Path, ".html")
}

// IsFilmPage tells IMSDb's page about a script, which its lists link to.
func IsFilmPage(u *url.URL) bool {
	return u != nil && strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") == "imsdb.com" && strings.HasPrefix(u.Path, "/Movie Scripts/")
}

// FilmPage puts the way to the script first on that page: an article reader
// finds only what its visitors said.
func FilmPage(body []byte, pageURL string) (*doc.Document, error) {
	d, err := Article(body, pageURL)
	if err != nil {
		return nil, err
	}
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	d.Title = strings.TrimSuffix(strings.TrimSuffix(d.Title, " at IMSDb."), " Script")
	base, _ := url.Parse(pageURL)
	top := doc.Paragraph{Text: doc.Inline{{Text: "IMSDb has no script of it."}}}
	find(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode || n.DataAtom != atom.A || base == nil {
			return false
		}
		u, err := base.Parse(attr(n, "href"))
		if err != nil || !IsFilm(u) {
			return false
		}
		d.Links = append(d.Links, doc.Link{Href: u.String(), Text: "Read the script"})
		top.Text = doc.Inline{{Text: "Read the script", Style: doc.Bold, Link: len(d.Links)}}
		return true
	})
	d.Blocks = append([]doc.Block{top}, d.Blocks...)
	return d, nil
}

// Film reads a script of IMSDb.
func Film(body []byte, pageURL string) (*doc.Document, error) {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	script := find(root, byClass("scrtext"))
	if script == nil {
		return Article(body, pageURL)
	}
	d := &doc.Document{URL: pageURL, Title: filmTitle(pageURL), Lang: "en", Origin: "live", Meta: []doc.KV{{Key: "site", Value: "IMSDb"}}}
	var writers []string
	walk(root, func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.DataAtom == atom.A && strings.Contains(attr(n, "href"), "writer.php") {
			writers = append(writers, collapseSpace(textContent(n)))
		}
		return true
	})
	if len(writers) > 0 {
		d.Byline = strings.Join(writers, ", ")
		d.Meta = append(d.Meta, doc.KV{Key: "by", Value: d.Byline})
	}
	d.Blocks = filmBlocks(filmLines(script))
	return d, nil
}

// filmTitle: "/scripts/Big-Lebowski,-The.html" is "The Big Lebowski".
func filmTitle(pageURL string) string {
	u, err := url.Parse(pageURL)
	if err != nil {
		return ""
	}
	t := strings.ReplaceAll(strings.TrimSuffix(path.Base(u.Path), ".html"), "-", " ")
	for _, art := range []string{"The", "A", "An"} {
		if s, ok := strings.CutSuffix(t, ", "+art); ok {
			t = art + " " + s
		}
	}
	return t
}

// filmLine is a line of a script, and how many columns in it begins.
type filmLine struct {
	in   int
	text string // empty: a blank line
}

func filmLines(n *html.Node) []filmLine {
	var b strings.Builder
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			switch {
			case ch.Type == html.TextNode:
				b.WriteString(ch.Data)
			case ch.Type != html.ElementNode:
			case ch.DataAtom == atom.Script, ch.DataAtom == atom.Style, ch.DataAtom == atom.Title, ch.DataAtom == atom.Table, ch.DataAtom == atom.Form:
				// The table after the script is the site's own.
			case ch.DataAtom == atom.Br:
				b.WriteByte('\n')
			case ch.DataAtom == atom.P, ch.DataAtom == atom.Div:
				b.WriteString("\n\n")
				visit(ch)
				b.WriteString("\n\n")
			default:
				visit(ch)
			}
		}
	}
	visit(n)
	s := strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u00a0", " ", "\u0092", "’", "\u0091", "‘", "\u0093", "“", "\u0094", "”", "\u0096", "–", "\u0097", "—", "\u0085", "…").Replace(b.String())
	var out []filmLine
	for _, l := range strings.Split(s, "\n") {
		l = reRightMark.ReplaceAllString(strings.TrimRight(l, " \t\f"), "")
		in := 0
		for i, c := range l {
			if c == '\t' {
				in += 8 - in%8
			} else if c == ' ' || c == '\f' {
				in++
			} else {
				out = append(out, filmLine{in, strings.Join(strings.Fields(l[i:]), " ")})
				break
			}
		}
		if l == "" {
			out = append(out, filmLine{})
		}
	}
	return singleSpaced(out)
}

// singleSpaced takes the empty line after every line out of a script typed
// with double spacing, whose paragraphs are two and more apart.
func singleSpaced(ls []filmLine) []filmLine {
	lines, alone, wide := 0, 0, 0
	for i, l := range ls {
		if l.text == "" || i+1 >= len(ls) {
			continue
		}
		lines++
		if ls[i+1].text == "" {
			alone++
			if i+2 < len(ls) && ls[i+2].text == "" {
				wide++
			}
		}
	}
	if lines == 0 || alone*10 < lines*9 || wide*20 < lines {
		return ls
	}
	var out []filmLine
	for i := range ls {
		if ls[i].text == "" && i > 0 && ls[i-1].text != "" && (i+1 >= len(ls) || ls[i+1].text != "") {
			continue
		}
		out = append(out, ls[i])
	}
	return out
}

var (
	// reRightMark: a scene's number or the mark of a change, in the right margin.
	reRightMark = regexp.MustCompile(`(?:[ \t]{4,}|\t+)(?:[A-Z]?\d+[A-Z]?\.?)?[ \t]*\**$`)
	reScene     = regexp.MustCompile(`^(?:[A-Z]?\d+[A-Z]?[.)]?\s+)?((?:INT|EXT|INTERIOR|EXTERIOR|I/E|INT\.?\s?/\s?EXT|EXT\.?\s?/\s?INT)\b[.:,\s/-].*?)(?:\s+[A-Z]?\d+[A-Z]?[.)]?\*?)?$`)
	// rePageMark: what the pages of a script say of themselves.
	rePageMark   = regexp.MustCompile(`(?i)^(\*|\d{1,3}[a-z]?\.?|\(?continued\)?:?( ?\(\d+\))?( \d+\.?)?|\(more\)|page \d+\.?)$`)
	reTransition = regexp.MustCompile(`^(FADE|CUT|DISSOLVE|SMASH|MATCH|WIPE|IRIS|JUMP|QUICK|SLOW|BACK TO|INTERCUT|THE END|END|CREDITS|TITLE|SUPER|MONTAGE|ANGLE|CLOSE|ANOTHER|WIDE|POV|INSERT|FLASHBACK|LATER)\b`)
	reCueNote    = regexp.MustCompile(`\s*\([^)]*\)?$`)
	reContd      = regexp.MustCompile(`(?i)\s*\((cont.{0,3}d?\.?|continuing|continued|more)\)`)
)

// cueName is the name a line of a script gives a speech to: capitals, short,
// not a scene or a cut; "" for any other line.
func cueName(t string) string {
	who := reContd.ReplaceAllString(t, "")
	bare := who
	for reCueNote.MatchString(bare) {
		bare = reCueNote.ReplaceAllString(bare, "")
	}
	bare = strings.TrimSuffix(strings.TrimSpace(bare), ":")
	letters := 0
	for _, r := range bare {
		if unicode.IsLower(r) || strings.ContainsRune("!?\"“”:;", r) {
			return ""
		}
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters < 2 || len([]rune(bare)) > 38 || strings.HasSuffix(bare, "...") || strings.HasSuffix(bare, "-") || reTransition.MatchString(bare) || reScene.MatchString(bare) {
		return ""
	}
	return strings.TrimSuffix(strings.TrimSpace(who), ":")
}

// filmMargin is where what happens is written: under the scenes, or, in a
// script without them, the leftmost column with a fair part of the lines.
func filmMargin(ls []filmLine) int {
	scenes, all, n := map[int]int{}, map[int]int{}, 0
	for _, l := range ls {
		if l.text == "" {
			continue
		}
		n++
		all[l.in]++
		if reScene.MatchString(l.text) {
			scenes[l.in]++
		}
	}
	best, count := 0, 0
	for in, c := range scenes {
		if c > count || c == count && in < best {
			best, count = in, c
		}
	}
	if count >= 5 {
		// A scene's number may stand in the margin before it.
		return best
	}
	best = 1 << 30
	for in, c := range all {
		if c*12 >= n && in < best {
			best = in
		}
	}
	if best == 1<<30 {
		return 0
	}
	return best
}

// filmBlocks sets a script's lines: scenes as headings, speeches, and what
// happens between them as paragraphs.
func filmBlocks(ls []filmLine) []doc.Block {
	margin := filmMargin(ls)
	var kept []filmLine
	for _, l := range ls {
		if l.text != "" && rePageMark.MatchString(l.text) {
			continue
		}
		kept = append(kept, l)
	}
	ls = kept
	// The names that stand in a column of their own: such a name at the margin
	// is a speech too, though a blank line comes before its words.
	cast, over := map[string]bool{}, map[string]int{}
	next := func(i int) int { // the next written line after i, over at most one blank
		for j := i + 1; j < len(ls) && j <= i+2; j++ {
			if ls[j].text != "" {
				return j
			}
		}
		return -1
	}
	for i, l := range ls {
		if who := cueName(l.text); who != "" && l.in > margin+4 {
			if j := next(i); j > 0 && ls[j].in > margin+1 {
				cast[who] = true
			} else if j == i+1 {
				over[who]++ // the words are at the margin, under the name
			}
		}
	}
	var out []doc.Block
	for i := 0; i < len(ls); {
		l := ls[i]
		if l.text == "" {
			i++
			continue
		}
		if m := reScene.FindStringSubmatch(l.text); m != nil {
			out = append(out, doc.Heading{Level: 3, Text: doc.Inline{{Text: m[1]}}})
			i++
			continue
		}
		if who := cueName(l.text); who != "" {
			j := next(i)
			opens := i == 0 || ls[i-1].text == ""
			set := l.in > margin+4 && j > 0 && ls[j].in > margin+1       // in a column of its own
			flat := l.in <= margin+4 && opens && (j == i+1 || cast[who]) // or above its words, at the margin
			flat = flat || opens && j == i+1 && over[who] >= 3
			if j > 0 && (set || flat) && cueName(ls[j].text) == "" && !reScene.MatchString(ls[j].text) {
				var text doc.Inline
				text, i = filmSpeech(ls, j, margin, set)
				out = append(out, doc.Speech{Who: who, Text: text, Film: true})
				continue
			}
		}
		// What happens: the lines down to a blank one, a scene or a name.
		var in doc.Inline
		for start := i; i < len(ls) && ls[i].text != ""; i++ {
			t := ls[i].text
			if i > start {
				if reScene.MatchString(t) || ls[i].in > margin+4 && cueName(t) != "" {
					break
				}
				if deep := ls[i].in > margin+3 || ls[i-1].in > margin+3; deep {
					in = append(in, doc.Span{Break: true})
				} else if !strings.HasSuffix(ls[i-1].text, "-") || strings.HasSuffix(ls[i-1].text, "--") {
					in = append(in, doc.Span{Text: " "})
				}
			}
			in = append(in, doc.Span{Text: t})
		}
		out = append(out, doc.Paragraph{Text: in})
	}
	return out
}

// filmSpeech reads a speech from line i: its words, with what is said of how
// they are spoken in lines of their own. It gives the line after it.
func filmSpeech(ls []filmLine, i, margin int, set bool) (doc.Inline, int) {
	var in doc.Inline
	note, first := false, true
	for ; i < len(ls); i++ {
		t := ls[i].text
		if t == "" {
			// A page break leaves a gap; the speech goes on in its column.
			if set && i+1 < len(ls) && ls[i+1].text != "" && ls[i+1].in > margin+4 && ls[i+1].in <= ls[i-1].in+8 &&
				cueName(ls[i+1].text) == "" && !reTransition.MatchString(ls[i+1].text) {
				continue
			}
			break
		}
		if reScene.MatchString(t) || set && (ls[i].in <= margin+1 || !first && ls[i].in > ls[i-1].in+4 && cueName(t) != "") {
			break
		}
		style := doc.Style(0)
		switch {
		case strings.HasPrefix(t, "(") && (first || !note):
			if !first {
				in = append(in, doc.Span{Break: true})
			}
			note = true
		case !first && !note && len(in) > 0 && !in[len(in)-1].Break && (!strings.HasSuffix(in[len(in)-1].Text, "-") || strings.HasSuffix(in[len(in)-1].Text, "--")):
			in = append(in, doc.Span{Text: " "})
		case note && len(in) > 0 && !in[len(in)-1].Break:
			in = append(in, doc.Span{Text: " ", Style: doc.Italic})
		}
		if note {
			style = doc.Italic
		}
		in = append(in, doc.Span{Text: t, Style: style})
		if note && strings.Contains(t, ")") {
			note = false
			in = append(in, doc.Span{Break: true})
		}
		first = false
	}
	return trimInline(in), i
}
