package discover

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"w5f/internal/doc"
	"w5f/internal/webcomic"
)

func TestWebcomicPageDoc(t *testing.T) {
	env := testEnv(t)
	env.Fetcher = testFetcher()
	env.Fetcher.Offline = true
	c := webcomic.ByKey("xkcd")
	pg := webcomic.Page{N: 614, Title: "Woodpecker", Date: "2009-07-24", Images: []string{"https://x.example/a.png", "https://x.example/b.png"}, Said: "It is said.", Home: "https://xkcd.com/614/"}
	d := webcomicPageDoc(context.Background(), env, c, pg, 3340, false)
	if d.Title != "xkcd: Woodpecker (no. 614)" || !d.Pictures || d.Prev != "w5f:halls/webcomics/xkcd/613" || d.Next != "w5f:halls/webcomics/xkcd/615" {
		t.Errorf("%q %v %q %q", d.Title, d.Pictures, d.Prev, d.Next)
	}
	var ims []doc.Image
	for _, b := range d.Blocks {
		if im, ok := b.(doc.Image); ok {
			ims = append(ims, im)
		}
	}
	if len(ims) != 2 || ims[0].Caption != "" || ims[1].Caption != "It is said." {
		t.Errorf("pictures: %+v", ims)
	}
	if v := Judge(d, webcomicsKey); !v.OK() {
		t.Errorf("turned away: %v", v.Reasons)
	}
	if txt := hallText(d); !strings.Contains(txt, "keep my place here") {
		t.Errorf("no way to keep the place:\n%s", txt)
	}
	c.SetMark(env.DB, 614)
	if txt := hallText(webcomicPageDoc(context.Background(), env, c, pg, 614, false)); strings.Contains(txt, "keep my place here") || strings.Contains(txt, "next\u00a0→") {
		t.Errorf("at the last page, where the reader is:\n%s", txt)
	}
}

// A story is drawn where the reader is, never out of its middle, and the
// shelf offers to go on, not a random page of it.
func TestWebcomicStory(t *testing.T) {
	env := testEnv(t)
	c := webcomic.ByKey("gunnerkrigg")
	draw := webcomicPick(c)
	if target, _, err := draw(context.Background(), env); err != nil || target != "w5f:halls/webcomics/gunnerkrigg/1?drawn" {
		t.Errorf("not begun: %q %v", target, err)
	}
	c.SetMark(env.DB, 88)
	if target, _, _ := draw(context.Background(), env); target != "w5f:halls/webcomics/gunnerkrigg/88?drawn" {
		t.Errorf("begun: %q", target)
	}
	txt := hallText(hallDoc(context.Background(), env, hallByKey(webcomicsKey)))
	for _, line := range strings.Split(txt, "\n") {
		if strings.HasPrefix(line, "Gunnerkrigg") && (!strings.Contains(line, "go on from 88") || strings.Contains(line, "a random one")) {
			t.Errorf("the story's line: %s", line)
		}
		if strings.HasPrefix(line, "xkcd") && !strings.Contains(line, "a random one") {
			t.Errorf("the strip's line: %s", line)
		}
	}
	for _, bad := range []string{"w5f:halls/webcomics/garfield", "w5f:halls/webcomics/garfield/3"} {
		if _, err := Route(context.Background(), bad, env); err == nil {
			t.Errorf("%s opens", bad)
		}
	}
}

func TestCommonsDrawn(t *testing.T) {
	for title, want := range map[string]bool{
		"File:OrteliusWorldMap.jpeg": true, "File:Digestive system diagram en.svg": true, "File:The solar interior.svg": true,
		"File:Snail diagram-en edit1.svg": true, "File:Circulatory System ar.svg": false, "File:Inca terrace cut-tr.svg": false,
		"File:Polychaeta anatomy nl.svg": false, "File:Email-map-simple-animation.gif": false,
	} {
		if commonsDrawn(title) != want {
			t.Errorf("%s: %v", title, !want)
		}
	}
}

func TestLeventhalDrawsOnlyFreeMaps(t *testing.T) {
	m := func(id, reuse, genre string) map[string]any {
		return map[string]any{"id": id, "attributes": map[string]any{"title_info_primary_tsi": "Map " + id, "reuse_allowed_ssi": reuse,
			"exemplary_image_ssi": "img:" + id, "genre_specific_ssim": []string{genre}, "date_tsim": []string{"1775"}, "note_tsim": []string{"Relief shown by hachures."}}}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/search/") {
			b, _ := json.Marshal(map[string]any{"data": m("c", "no restrictions", "")})
			w.Write(b)
			return
		}
		b, _ := json.Marshal([]any{m("a", "contact host", ""), m("b", "no restrictions", "Fire insurance maps"), m("c", "no restrictions", "Nautical charts")})
		fmt.Fprintf(w, `{"meta":{"pages":{"total_pages":1}},"data":%s}`, b)
	}))
	defer srv.Close()
	swap(t, &leventhalSite, srv.URL)
	env := testEnv(t)
	env.Fetcher = testFetcher()
	for range 6 {
		target, title, err := leventhalPick(context.Background(), env)
		if err != nil || target != "w5f:discover/plate?src=leventhal&id=c" || title != "Map c" {
			t.Fatalf("drawn %q %q %v", target, title, err)
		}
	}
	d, err := Route(context.Background(), "w5f:discover/plate?src=leventhal&id=c", env)
	if err != nil {
		t.Fatal(err)
	}
	if im, ok := d.Blocks[0].(doc.Image); !ok || im.Src != "https://iiif.digitalcommonwealth.org/iiif/2/img:c/full/1024,/0/default.jpg" {
		t.Errorf("%+v", d.Blocks[0])
	}
	if v := Judge(d, "maps"); !v.OK() {
		t.Errorf("turned away: %v", v.Reasons)
	}
}
