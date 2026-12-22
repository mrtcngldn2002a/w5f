package htmlconv

import (
	"bytes"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"w5f/internal/doc"
)

// IsRadio tells the Generic Radio Workshop's library of old radio scripts.
func IsRadio(u *url.URL) bool {
	return u != nil && strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") == "genericradio.com"
}

// Radio reads a script of the Generic Radio Workshop: its series, show and
// date, its cast, folded, and the script with its speeches set. The site's
// lists of series and shows are tables, which an article reader runs
// together.
func Radio(body []byte, pageURL string) (*doc.Document, error) {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	script := find(root, byClass("scriptbody"))
	if script == nil {
		return Generic(bytes.NewReader(body), pageURL)
	}
	u, _ := url.Parse(pageURL)
	d := &doc.Document{URL: pageURL, Lang: "en", Origin: "live", Meta: []doc.KV{{Key: "site", Value: "Generic Radio Workshop"}}}
	c := newConverter(d, u)
	series := ""
	if h := find(root, func(n *html.Node) bool { return n.Type == html.ElementNode && n.DataAtom == atom.H2 }); h != nil {
		for _, l := range strings.Split(doc.Inline(c.inlineChildren(h, 0, 0)).PlainText(), "\n") {
			k, v, ok := strings.Cut(collapseSpace(l), ":")
			if v = strings.TrimSpace(v); !ok || v == "" {
				continue
			}
			if k == "Show" {
				d.Title = v
			} else {
				if k == "Series" {
					series = v
				}
				d.Meta = append(d.Meta, doc.KV{Key: strings.ToLower(k), Value: v})
			}
		}
	}
	switch {
	case d.Title == "":
		d.Title = series
	case series != "":
		d.Title += " — " + series // "Episode #1" alone says nothing
	}
	if cast := find(root, byClass("aboutblock")); cast != nil {
		if b := c.blocks(cast); len(b) > 0 {
			d.Blocks = append(d.Blocks, doc.Collapsible{Show: "the cast", Hide: "the cast", Blocks: b})
		}
	}
	said := &doc.Document{Blocks: c.blocks(script)}
	doc.Stage(said)
	d.Blocks = append(d.Blocks, said.Blocks...)
	d.Renumber()
	return d, nil
}
