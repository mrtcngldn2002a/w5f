package htmlconv

import (
	"net/url"
	"strings"
	"testing"

	"w5f/internal/doc"
)

// outline writes a document's blocks a line each, for comparing.
func outline(bs []doc.Block) string {
	var b strings.Builder
	for _, x := range bs {
		switch x := x.(type) {
		case doc.Heading:
			b.WriteString("# " + x.Text.PlainText())
		case doc.Paragraph:
			b.WriteString("- " + x.Text.PlainText())
		case doc.Speech:
			b.WriteString(x.Who + "> " + x.Text.PlainText())
		case doc.Collapsible:
			b.WriteString("+ " + x.Show)
		}
		b.WriteString("\n")
	}
	return strings.ReplaceAll(b.String(), "\n\n", "\n")
}

func TestFilm(t *testing.T) {
	page := `<html><body><table><tr><td class="scrtext"><pre><html><head><script>
<b><!--
</b>if (window!= top) top.location.href=location.href
<b>// -->
</b></script><title>x</title></head><pre>
<b>INT. FITTS HOUSE - NIGHT                                        12
</b>
On VIDEO: JANE lays in bed. She's
sixteen, with dark eyes.

<b>                    JANE (CONT'D)
</b>              (snorts)
          What a lame-o. Somebody should put
          him out of his misery.

Her mind wanders for a beat.

<b>                    RICKY (O.C.)
</b>          Want me to kill him
                    (MORE)
                                                            2.
<b>                                               CUT TO:
</b>
<b>EXT. TRAIL - DAY
</b>
LESTER

We are flying.
</pre><table><tr><td><b>Alien</b> <a href="/writer.php?w=Alan Ball">Alan Ball</a></td></tr></table></td></tr></table></body></html>`
	raw := "https://imsdb.com/scripts/Big-Lebowski,-The.html"
	u, _ := url.Parse(raw)
	if !IsFilm(u) {
		t.Fatal("not a film")
	}
	d, err := Film([]byte(page), raw)
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "The Big Lebowski" || d.Byline != "Alan Ball" {
		t.Errorf("%q by %q", d.Title, d.Byline)
	}
	want := `# INT. FITTS HOUSE - NIGHT
- On VIDEO: JANE lays in bed. She's sixteen, with dark eyes.
JANE> (snorts)
What a lame-o. Somebody should put him out of his misery.
- Her mind wanders for a beat.
RICKY (O.C.)> Want me to kill him
- CUT TO:
# EXT. TRAIL - DAY
- LESTER
- We are flying.
`
	if got := outline(d.Blocks); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestFilmPage(t *testing.T) {
	page := `<html><head><title>Alien Script at IMSDb.</title></head><body><p>` + strings.Repeat("A classic, one of its kind. ", 20) +
		`</p><a href="/scripts/Alien.html">Read "Alien" Script</a></body></html>`
	d, err := FilmPage([]byte(page), "https://imsdb.com/Movie%20Scripts/Alien%20Script.html")
	if err != nil {
		t.Fatal(err)
	}
	p, ok := d.Blocks[0].(doc.Paragraph)
	if !ok || p.Text[0].Link == 0 || d.Links[p.Text[0].Link-1].Href != "https://imsdb.com/scripts/Alien.html" {
		t.Errorf("no way to the script: %#v", d.Blocks[0])
	}
}

func TestRadio(t *testing.T) {
	page := `<html><body><h2>Series: Dragnet<br><link rel='stylesheet'>
Show: Big Jesus<br>
Date: Dec 22 1953</h2><div class='aboutblock'><p>CAST:<br />JOE FRIDAY</p></div><div class='scriptbody'>` +
		strings.Repeat(`<p class="outdent">SOUND: </p><p>DOOR OPENS OFF</p>
<p class="outdent">ED: </p><p>Friday. Got a minute?</p><p class="outdent">BEN: </p><p>Sure, Skipper.</p>`, 9) + `</div></body></html>`
	d, err := Radio([]byte(page), "https://www.genericradio.com/show/1")
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "Big Jesus — Dragnet" || d.Meta[2].Value != "Dec 22 1953" {
		t.Errorf("%q %v", d.Title, d.Meta)
	}
	if got := outline(d.Blocks[:4]); got != "+ the cast\n- SOUND: DOOR OPENS OFF\nED> Friday. Got a minute?\nBEN> Sure, Skipper.\n" {
		t.Errorf("got\n%s", got)
	}
}
