// Package doc defines the W5F document model. Every source (web page, wiki
// page, feed item, book chapter, gemtext) is converted into a Document before
// it reaches the reader, so the reader only ever deals with one format.
package doc

import (
	"net/url"
	"strings"
)

// Document is a normalized, source-independent piece of readable content.
type Document struct {
	URL    string
	Title  string
	Byline string
	Lang   string // BCP 47 language tag if known ("en", "tr")
	// Ref identifies a stored record the page shows (e.g. "item:42"), so
	// actions like star or mark-read know what they apply to.
	Ref string
	// Catalog is the library call number when the adapter knows it
	// (feed items, books); pages derive theirs from the address.
	Catalog string
	// Next and Prev are addresses of the following/preceding part (book
	// chapters); the reader binds them to ] and [.
	Next, Prev string
	// Resume, when > 0, is the fraction of the page to scroll to on open.
	Resume float64
	Meta   []KV
	Blocks []Block
	Links  []Link // 1-based: Span.Link == n refers to Links[n-1]
	// Collapsibles is the number of Collapsible blocks; their IDs are 1..n.
	Collapsibles int
	Origin       string // "live", "cache", "file", "archive"
	// Searches are the page's own search boxes, the likeliest first.
	Searches []Search
	// Pictures: the reader draws the page's pictures in it (a plate);
	// elsewhere each is a line, shown large with z.
	Pictures bool
}

// Search is a site's search box (a GET form): the reader asks for the words
// and opens the address the form would have sent a browser to.
type Search struct {
	Action string // http(s) address the form goes to, without a query
	Field  string // the name of the box the words go in
	Params []KV   // the form's fixed values (hidden fields, defaults), in order
	Label  string // the box's own wording ("Search articles"), if any
}

// URL is the address of the results for words.
func (s Search) URL(words string) string {
	var q []string
	for _, p := range s.Params {
		q = append(q, url.QueryEscape(p.Key)+"="+url.QueryEscape(p.Value))
	}
	q = append(q, url.QueryEscape(s.Field)+"="+url.QueryEscape(words))
	return s.Action + "?" + strings.Join(q, "&")
}

// KV is an ordered metadata pair (object class, rating, tags...).
type KV struct{ Key, Value string }

// Link is a hyperlink target referenced by index from inline spans.
type Link struct {
	Href string
	Text string
}

// Block is a block-level element.
type Block interface{ block() }

type (
	Heading struct {
		Level int
		Text  Inline
	}
	Paragraph struct{ Text Inline }
	// Speech is what someone says in a play or a script, set apart from the
	// stage directions. Film sets it as a screenplay does: the name in the
	// middle, the words in a column of their own.
	Speech struct {
		Who  string
		Text Inline
		Film bool
	}
	Quote struct{ Blocks []Block }
	List  struct {
		Ordered bool
		Items   [][]Block
	}
	Table struct {
		Header bool // first row is a header row
		Rows   [][]Inline
	}
	// Collapsible is a folded section (Wikidot [[collapsible]], tabs, spoilers).
	// It starts closed unless Open is set by the converter.
	Collapsible struct {
		ID     int
		Show   string // label while closed
		Hide   string // label while open (may be empty)
		Blocks []Block
		Open   bool
	}
	Image struct {
		Src     string
		Alt     string
		Caption string
	}
	Rule   struct{}
	Pre    struct{ Text string }
	Notice struct {
		Kind string // "info", "warn", "gimmick", "archive"
		Text string
	}
	Footnotes struct{ Notes []Footnote }
	// Columns sets blocks side by side on a wide page; on a narrow one
	// they follow each other.
	Columns struct{ Cols [][]Block }
	// Embed is an unresolved embedded document (e.g. a Wikidot HTML block).
	// The source layer replaces it with the embedded content or removes it;
	// the renderer only sees it when resolution was not possible.
	Embed struct{ Src string }
)

// Footnote is a single numbered footnote.
type Footnote struct {
	Label string
	Text  Inline
}

func (Heading) block()     {}
func (Paragraph) block()   {}
func (Speech) block()      {}
func (Quote) block()       {}
func (List) block()        {}
func (Table) block()       {}
func (Collapsible) block() {}
func (Image) block()       {}
func (Rule) block()        {}
func (Pre) block()         {}
func (Notice) block()      {}
func (Columns) block()     {}
func (Footnotes) block()   {}
func (Embed) block()       {}

// Style is a bit set of inline text styles.
type Style uint8

const (
	Bold Style = 1 << iota
	Italic
	Underline
	Strike
	Code
	Redacted
	Sup
)

// Span is a run of text sharing one style and (optionally) one link.
type Span struct {
	Text  string
	Style Style
	Link  int  // 0 = no link, otherwise 1-based index into Document.Links
	Break bool // hard line break; Text is ignored
}

// Inline is a sequence of spans forming flowing text.
type Inline []Span

// PlainText returns the inline content without styling.
func (in Inline) PlainText() string {
	var b []byte
	for _, s := range in {
		if s.Break {
			b = append(b, '\n')
			continue
		}
		b = append(b, s.Text...)
	}
	return string(b)
}
