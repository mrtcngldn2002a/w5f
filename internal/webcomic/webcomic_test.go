package webcomic

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"w5f/internal/fetch"
	"w5f/internal/store"
)

func picture(t *testing.T, w, h int) []byte {
	t.Helper()
	im := image.NewGray(image.Rect(0, 0, w, h))
	im.Set(0, 0, color.White)
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// sites stands in for the five sites, in the shapes they had on 2026-12-22.
func sites(t *testing.T) *fetch.Fetcher {
	t.Helper()
	pic := picture(t, 300, 100)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if filepath.Ext(r.URL.Path) == ".png" {
			w.Header().Set("Content-Type", "image/png")
			w.Write(pic)
			return
		}
		switch r.URL.RequestURI() {
		case "/x/info.0.json":
			fmt.Fprint(w, `{"num": 3340}`)
		case "/x/614/info.0.json":
			fmt.Fprintf(w, `{"month":"7","num":614,"year":"2009","alt":"If you don't have an extension cord","img":"http://%s/x/woodpecker.png","title":"Woodpecker","day":"24"}`, r.Host)
		case "/x/1663/info.0.json":
			fmt.Fprint(w, `{"num":1663,"title":"Garden","img":"https://imgs.xkcd.com/comics/"}`)
		case "/q/index.php":
			fmt.Fprint(w, `<a href="index.php?comic=4555"><div class="arrowholder"><div id="leftarrow"></div></div></a><a href="http://q/index.php?comic=9999">an old one</a>`)
		case "/q/index.php?comic=2000":
			fmt.Fprint(w, `<title>Dinosaur Comics - July 13th, 2011 - awesome fun times!</title><img src="/logo5.png" class="logo"><img src="comics/2000.png" class="comic" title="DID YOU KNOW">`)
		case "/g/?p=1":
			fmt.Fprint(w, `<img class="comic_image" src="/comics/1.png" alt="Page 1"><a href="?p=2"><img alt="Next"></a><a href="?p=3352"><img alt="Latest"></a>`)
		case "/g/?p=4000":
			fmt.Fprint(w, `<img class="comic_image" src="/comics/3352.png" alt="Page 3352">`)
		case "/g/archives/":
			fmt.Fprint(w, `<a class="chapter_button" href="../?p=1"><strong>Chapter 1: The Shadow and the Robot</strong></a><a class="chapter_button" href="../?p=17"><strong>Chapter 2: Schoolyard Myths</strong></a>`)
		case "/s/?id=archive":
			fmt.Fprint(w, `<div id="adv2Div"><div class="archivediv"><h2> Chapter 1</h2><a href="comic2.php?page=1">1</a><a href="comic2.php?page=560">560</a></div></div>
<div id="adv1Div"><div class="archivediv"><h2> Prologue</h2><a href="comic.php?page=1">1</a></div><div class="archivediv"><h2> Chapter 1</h2><a href="comic.php?page=68">68</a><a href="comic.php?page=974">974</a></div></div>`)
		case "/s/comic2.php?page=3":
			fmt.Fprint(w, `<img src="nav.png" class="button"><img class='comicnormal' src="adv2/page_3.png ">`)
		case "/e/":
			fmt.Fprint(w, `<a href="/comic/1"><img></a><a href="/comic/685"><img></a><a href="/comic/9000">in the text</a>`)
		case "/e/comic/30":
			fmt.Fprint(w, `<div class='title'><h3>The Analytics at the Bar</h3></div><img class="comicImg" src="/bar.png"><img class="comicImg" src="/bar2.png"><div class="altText"> All the girls left </div><div id=explanation><p>Quine was  a philosopher.</p><p> </p></div>`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	for p, dir := range map[*string]string{&xkcdSite: "/x", &qwantz: "/q", &gunner: "/g", &silent: "/s", &existence: "/e"} {
		old := *p
		*p = srv.URL + dir
		t.Cleanup(func() { *p = old })
	}
	f := fetch.New("", "test")
	f.HostGap = 0
	return f
}

func TestPagesOfEachSite(t *testing.T) {
	f := sites(t)
	ctx := context.Background()
	for _, c := range []struct {
		key           string
		n, last, imgs int
		title, date   string
		said          string
	}{
		{"xkcd", 614, 3340, 1, "Woodpecker", "2009-07-24", "If you don't have an extension cord"},
		{"qwantz", 2000, 4556, 1, "2000", "July 13th, 2011", "DID YOU KNOW"},
		{"gunnerkrigg", 1, 3352, 1, "Page 1", "", ""},
		{"sssscomic", 977, 1534, 1, "Adventure 2, page 3", "", ""},
		{"existential", 30, 686, 2, "The Analytics at the Bar", "", "All the girls left"},
	} {
		k := ByKey(c.key)
		p, err := k.Page(ctx, f, c.n)
		if err != nil || len(p.Images) != c.imgs || p.Title != c.title || p.Date != c.date || p.Said != c.said || p.N != c.n {
			t.Errorf("%s %d: %+v %v", c.key, c.n, p, err)
		}
		if last, err := k.Last(ctx, f); err != nil || last != c.last {
			t.Errorf("%s ends at %d, %v; want %d", c.key, last, err, c.last)
		}
	}
	// A program instead of a picture, the number left out, and past the end.
	for key, n := range map[string]int{"xkcd": 1663, "gunnerkrigg": 4000, "sssscomic": 5000} {
		if p, err := ByKey(key).Page(ctx, f, n); err == nil {
			t.Errorf("%s %d opens: %+v", key, n, p)
		}
	}
	if _, err := ByKey("xkcd").Page(ctx, f, 404); err == nil {
		t.Error("xkcd 404 opens")
	}
}

func TestChapters(t *testing.T) {
	f := sites(t)
	chs, err := ByKey("sssscomic").Chapters(context.Background(), f)
	if err != nil || len(chs) != 3 || chs[0] != (Chapter{1, "Adventure 1 · Prologue"}) || chs[2] != (Chapter{975, "Adventure 2 · Chapter 1"}) {
		t.Fatalf("%v %v", chs, err)
	}
	if got := ChapterOf(chs, 100); got != "Adventure 1 · Chapter 1" {
		t.Errorf("page 100 is in %q", got)
	}
	if chs, _ := ByKey("gunnerkrigg").Chapters(context.Background(), f); len(chs) != 2 || chs[1].N != 17 {
		t.Errorf("Gunnerkrigg: %v", chs)
	}
}

func TestStep(t *testing.T) {
	x := ByKey("xkcd")
	for _, c := range [][4]int{{403, 1, 3340, 405}, {405, -1, 3340, 403}, {1, -1, 3340, 0}, {3340, 1, 3340, 0}, {7, 1, 0, 8}} {
		if got := x.Step(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("Step(%d, %d, %d) = %d", c[0], c[1], c[2], got)
		}
	}
}

// The reader's place follows page after page, and stays where it is when a
// page is opened out of its turn.
func TestTurnKeepsThePlace(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := ByKey("xkcd")
	at := 0
	for _, s := range [][2]int{{900, 0}, {1, 1}, {2, 2}, {1, 2}, {2000, 2}, {3, 3}} {
		c.Turn(db, s[0])
		if at = c.Mark(db); at != s[1] {
			t.Fatalf("after page %d the place is %d, want %d", s[0], at, s[1])
		}
	}
	c.SetMark(db, 403)
	if c.Turn(db, 405); c.Mark(db) != 405 {
		t.Errorf("the place stops before 404: %d", c.Mark(db))
	}
	if n := ByKey("qwantz").Mark(db); n != 0 {
		t.Errorf("comics share a place: %d", n)
	}
}

func TestSheet(t *testing.T) {
	one := picture(t, 300, 100)
	if b, err := sheet([][]byte{one}, ""); err != nil || !bytes.Equal(b, one) {
		t.Errorf("a lone picture is changed: %v", err)
	}
	size := func(parts [][]byte, said string) image.Point {
		b, err := sheet(parts, said)
		if err != nil {
			t.Fatal(err)
		}
		c, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		return image.Pt(c.Width, c.Height)
	}
	if s := size([][]byte{one, picture(t, 200, 50)}, ""); s != image.Pt(300, 150) {
		t.Errorf("two pictures make %v", s)
	}
	short, long := size([][]byte{one}, "Said."), size([][]byte{one}, "Said at some length, so that it takes several lines under a picture as narrow as this one is.")
	if short.Y <= 100 || long.Y <= short.Y || long.X != 300 {
		t.Errorf("captions: %v, %v", short, long)
	}
}

func TestViewerPages(t *testing.T) {
	p := &Pages{Comic: ByKey("existential"), F: sites(t), N: 686}
	rc, err := p.Open(29)
	if err != nil {
		t.Fatal(err)
	}
	c, _, err := image.DecodeConfig(rc)
	if err != nil || c.Width != 300 || c.Height <= 200 {
		t.Errorf("%+v %v", c, err)
	}
	if _, err := p.Open(686); err == nil {
		t.Error("a page past the end opens")
	}
}
