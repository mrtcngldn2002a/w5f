// Package webcomic reads five webcomics from their own sites, one page at a
// time as the reader turns to it (the owner, 2026-12-22): three strips,
// where every number stands alone, and two long stories told in pages.
// Nothing is downloaded ahead of the reader or kept beyond the page cache.
package webcomic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"w5f/internal/fetch"
	"w5f/internal/store"
)

// Comic is one webcomic. Its pages are numbered from 1 to Last.
type Comic struct {
	Key, Name, By, What string
	Home                string
	Story               bool // one story, read from its first page on

	page     func(ctx context.Context, f *fetch.Fetcher, n int) (Page, error)
	last     func(ctx context.Context, f *fetch.Fetcher) (int, error)
	chapters func(ctx context.Context, f *fetch.Fetcher) ([]Chapter, error)
}

// Page is one number of a comic.
type Page struct {
	N      int
	Title  string
	Date   string
	Images []string // one under the other
	Said   string   // what the artist hid under the pointer (a title attribute)
	Notes  []string // the artist's explanation, or a transcript
	Home   string   // the page at its site
}

// Chapter is where a part of a story begins.
type Chapter struct {
	N    int
	Name string
}

// The sites, variables so tests can stand in for them.
var (
	xkcdSite  = "https://xkcd.com"
	qwantz    = "https://www.qwantz.com"
	gunner    = "https://www.gunnerkrigg.com"
	silent    = "https://www.sssscomic.com"
	existence = "https://existentialcomics.com"
)

// All are the comics, as the shelf lists them.
var All = []*Comic{
	{Key: "gunnerkrigg", Name: "Gunnerkrigg Court", By: "Tom Siddell", Home: "https://www.gunnerkrigg.com/", Story: true,
		What: "a girl at a strange school, its robots, and the forest across the bridge; since 2005",
		page: gunnerPage, last: gunnerLast, chapters: gunnerChapters},
	{Key: "sssscomic", Name: "Stand Still. Stay Silent", By: "Minna Sundberg", Home: "https://www.sssscomic.com/", Story: true,
		What: "ninety years after the end of the world, a small crew goes into the silent lands; in two adventures",
		page: silentPage, last: silentLast, chapters: silentChapters},
	{Key: "xkcd", Name: "xkcd", By: "Randall Munroe", Home: "https://xkcd.com/",
		What: "stick figures on romance, sarcasm, maths and language",
		page: xkcdPage, last: xkcdLast},
	{Key: "qwantz", Name: "Dinosaur Comics", By: "Ryan North", Home: "https://www.qwantz.com/",
		What: "the same six pictures of dinosaurs since 2003, and new words every time",
		page: qwantzPage, last: qwantzLast},
	{Key: "existential", Name: "Existential Comics", By: "Corey Mohler", Home: "https://existentialcomics.com/",
		What: "philosophers in bars, at board games and at work, each explained underneath",
		page: existentialPage, last: existentialLast},
}

// ByKey is the comic of that key, or nil.
func ByKey(key string) *Comic {
	for _, c := range All {
		if c.Key == key {
			return c
		}
	}
	return nil
}

// Page reads page n.
func (c *Comic) Page(ctx context.Context, f *fetch.Fetcher, n int) (Page, error) {
	if n < 1 {
		return Page{}, errors.New(c.Name + " begins at 1")
	}
	p, err := c.page(ctx, f, n)
	if err != nil {
		return p, fmt.Errorf("%s %d: %w", c.Name, n, err)
	}
	p.N = n
	return p, nil
}

// Last is the number of the newest page.
func (c *Comic) Last(ctx context.Context, f *fetch.Fetcher) (int, error) {
	n, err := c.last(ctx, f)
	if err == nil && n < 1 {
		err = errors.New("no newest page")
	}
	if err != nil {
		return 0, fmt.Errorf("%s: %w", c.Name, err)
	}
	return n, nil
}

// Chapters are the parts of a story (none for a strip).
func (c *Comic) Chapters(ctx context.Context, f *fetch.Fetcher) ([]Chapter, error) {
	if c.chapters == nil {
		return nil, nil
	}
	return c.chapters(ctx, f)
}

// Step is the page after n (dir 1) or before it (-1), over the number xkcd
// left out; 0: there is none.
func (c *Comic) Step(n, dir, last int) int {
	n += dir
	if c.Key == "xkcd" && n == 404 {
		n += dir
	}
	if n < 1 || last > 0 && n > last {
		return 0
	}
	return n
}

// --- the reader's place ---

func markKey(key string) string { return "webcomic:" + key }

// Mark is the page the reader is at, 0 when it is not begun.
func (c *Comic) Mark(db *store.DB) int {
	if db == nil {
		return 0
	}
	n, _ := strconv.Atoi(db.Get(markKey(c.Key)))
	return n
}

// SetMark keeps the reader's place.
func (c *Comic) SetMark(db *store.DB, n int) error {
	if db == nil || n < 1 {
		return nil
	}
	return db.Set(markKey(c.Key), strconv.Itoa(n))
}

// Turn follows the reader to page n when it comes right after their place.
// A page opened out of its turn (a random one, a look back) leaves the
// place where it was.
func (c *Comic) Turn(db *store.DB, n int) {
	if m := c.Mark(db); n == c.Step(m, 1, 0) || m == 0 && n == 2 {
		_ = c.SetMark(db, n)
	}
}

// --- reading the sites ---

func body(ctx context.Context, f *fetch.Fetcher, raw string) ([]byte, *url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, nil, err
	}
	resp, err := f.Get(ctx, u, fetch.Options{})
	if err != nil {
		return nil, nil, err
	}
	return resp.Body, u, nil
}

func html(ctx context.Context, f *fetch.Fetcher, raw string) (*goquery.Document, *url.URL, error) {
	b, u, err := body(ctx, f, raw)
	if err != nil {
		return nil, nil, err
	}
	gq, err := goquery.NewDocumentFromReader(bytes.NewReader(b))
	return gq, u, err
}

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

// pictures are the addresses of the pictures sel finds.
func pictures(gq *goquery.Document, base *url.URL, sel string) []string {
	var out []string
	gq.Find(sel).Each(func(_ int, s *goquery.Selection) {
		if u, err := base.Parse(strings.TrimSpace(s.AttrOr("src", ""))); err == nil && s.AttrOr("src", "") != "" {
			out = append(out, u.String())
		}
	})
	return out
}

// number is the number re finds first in s.
func number(re *regexp.Regexp, s string) int {
	if m := re.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

var errNoPicture = errors.New("no picture on this page")

func whole(p Page) (Page, error) {
	if len(p.Images) == 0 {
		return p, errNoPicture
	}
	return p, nil
}

// xkcd answers in JSON.
type xkcdComic struct {
	Num              int
	Year, Month, Day string
	Title, Alt, Img  string
	Transcript       string
}

func xkcdGet(ctx context.Context, f *fetch.Fetcher, raw string) (x xkcdComic, err error) {
	b, _, err := body(ctx, f, raw)
	if err != nil {
		return x, err
	}
	return x, json.Unmarshal(b, &x)
}

var rePictureName = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|webp)$`)

func xkcdPage(ctx context.Context, f *fetch.Fetcher, n int) (Page, error) {
	home := fmt.Sprintf("%s/%d/", xkcdSite, n)
	if n == 404 {
		return Page{Home: home}, errors.New("not found (that is the joke: there is no 404)")
	}
	x, err := xkcdGet(ctx, f, home+"info.0.json")
	if err != nil {
		return Page{}, err
	}
	p := Page{Title: x.Title, Said: x.Alt, Home: home}
	if y, _ := strconv.Atoi(x.Year); y > 0 {
		m, _ := strconv.Atoi(x.Month)
		d, _ := strconv.Atoi(x.Day)
		p.Date = fmt.Sprintf("%04d-%02d-%02d", y, m, d)
	}
	if rePictureName.MatchString(x.Img) { // a few are programs, not pictures
		p.Images = []string{x.Img}
	}
	return whole(p)
}

func xkcdLast(ctx context.Context, f *fetch.Fetcher) (int, error) {
	x, err := xkcdGet(ctx, f, xkcdSite+"/info.0.json")
	return x.Num, err
}

var reComicNo = regexp.MustCompile(`comic[=/](\d+)`)

func qwantzPage(ctx context.Context, f *fetch.Fetcher, n int) (Page, error) {
	home := fmt.Sprintf("%s/index.php?comic=%d", qwantz, n)
	gq, base, err := html(ctx, f, home)
	if err != nil {
		return Page{}, err
	}
	p := Page{Title: strconv.Itoa(n), Images: pictures(gq, base, "img.comic"), Home: home,
		Said: clean(gq.Find("img.comic").AttrOr("title", ""))}
	// "Dinosaur Comics - July 13th, 2011 - awesome fun times!"
	if parts := strings.Split(clean(gq.Find("title").First().Text()), " - "); len(parts) == 3 {
		p.Date = parts[1]
	}
	return whole(p)
}

// qwantzLast: the front page is the newest comic, and its left arrow goes to
// the one before it.
func qwantzLast(ctx context.Context, f *fetch.Fetcher) (int, error) {
	gq, _, err := html(ctx, f, qwantz+"/index.php")
	if err != nil {
		return 0, err
	}
	n := number(reComicNo, gq.Find("a:has(#leftarrow)").AttrOr("href", ""))
	if n == 0 {
		return 0, errors.New("the front page has changed")
	}
	return n + 1, nil
}

func existentialPage(ctx context.Context, f *fetch.Fetcher, n int) (Page, error) {
	home := fmt.Sprintf("%s/comic/%d", existence, n)
	gq, base, err := html(ctx, f, home)
	if err != nil {
		return Page{}, err
	}
	p := Page{Title: clean(gq.Find(".title h3").First().Text()), Images: pictures(gq, base, "img.comicImg"), Home: home,
		Said: clean(gq.Find(".altText").First().Text())}
	gq.Find("#explanation p").Each(func(_ int, s *goquery.Selection) {
		if t := clean(s.Text()); t != "" {
			p.Notes = append(p.Notes, t)
		}
	})
	return whole(p)
}

// existentialLast: the front page is the newest comic, and the only comics
// it links are the first and the one before it.
func existentialLast(ctx context.Context, f *fetch.Fetcher) (int, error) {
	gq, _, err := html(ctx, f, existence+"/")
	if err != nil {
		return 0, err
	}
	best := 0
	gq.Find("a:has(img)").Each(func(_ int, s *goquery.Selection) {
		best = max(best, number(reComicNo, s.AttrOr("href", "")))
	})
	if best == 0 {
		return 0, errors.New("the front page has changed")
	}
	return best + 1, nil
}

var rePageNo = regexp.MustCompile(`[?&]p(?:age)?=(\d+)`)

func gunnerPage(ctx context.Context, f *fetch.Fetcher, n int) (Page, error) {
	home := fmt.Sprintf("%s/?p=%d", gunner, n)
	gq, base, err := html(ctx, f, home)
	if err != nil {
		return Page{}, err
	}
	// Past its end the site shows its newest page.
	if alt := gq.Find("img.comic_image").AttrOr("alt", ""); alt != fmt.Sprintf("Page %d", n) {
		return Page{}, errors.New("no such page")
	}
	return whole(Page{Title: fmt.Sprintf("Page %d", n), Images: pictures(gq, base, "img.comic_image"), Home: home})
}

func gunnerLast(ctx context.Context, f *fetch.Fetcher) (int, error) {
	gq, _, err := html(ctx, f, gunner+"/?p=1")
	if err != nil {
		return 0, err
	}
	return number(rePageNo, gq.Find(`a:has(img[alt="Latest"])`).AttrOr("href", "")), nil
}

func gunnerChapters(ctx context.Context, f *fetch.Fetcher) ([]Chapter, error) {
	gq, _, err := html(ctx, f, gunner+"/archives/")
	if err != nil {
		return nil, err
	}
	var out []Chapter
	gq.Find("a.chapter_button").Each(func(_ int, s *goquery.Selection) {
		if n := number(rePageNo, s.AttrOr("href", "")); n > 0 {
			out = append(out, Chapter{n, clean(s.Text())})
		}
	})
	return out, nil
}

// Stand Still. Stay Silent numbers its two adventures apart (comic.php and
// comic2.php); here the second goes on where the first ends. silentArchive
// reads the archive: the first adventure's last page, both together, and the
// chapters.
func silentArchive(ctx context.Context, f *fetch.Fetcher) (first, all int, chs []Chapter, err error) {
	gq, _, err := html(ctx, f, silent+"/?id=archive")
	if err != nil {
		return 0, 0, nil, err
	}
	last := func(id string) (n int) {
		gq.Find(id + " a").Each(func(_ int, s *goquery.Selection) { n = max(n, number(rePageNo, s.AttrOr("href", ""))) })
		return n
	}
	first = last("#adv1Div")
	second := last("#adv2Div")
	if first == 0 || second == 0 {
		return 0, 0, nil, errors.New("the archive has changed")
	}
	for i, id := range []string{"#adv1Div", "#adv2Div"} {
		gq.Find(id + " .archivediv").Each(func(_ int, s *goquery.Selection) {
			n := number(rePageNo, s.Find("a").First().AttrOr("href", ""))
			if name := clean(s.Find("h2").Text()); n > 0 && name != "" {
				chs = append(chs, Chapter{n + i*first, fmt.Sprintf("Adventure %d · %s", i+1, name)})
			}
		})
	}
	return first, first + second, chs, nil
}

func silentPage(ctx context.Context, f *fetch.Fetcher, n int) (Page, error) {
	first, all, _, err := silentArchive(ctx, f)
	if err != nil {
		return Page{}, err
	}
	if n > all {
		return Page{}, errors.New("no such page")
	}
	home, title := fmt.Sprintf("%s/comic.php?page=%d", silent, n), fmt.Sprintf("Page %d", n)
	if n > first {
		home, title = fmt.Sprintf("%s/comic2.php?page=%d", silent, n-first), fmt.Sprintf("Adventure 2, page %d", n-first)
	}
	gq, base, err := html(ctx, f, home)
	if err != nil {
		return Page{}, err
	}
	return whole(Page{Title: title, Images: pictures(gq, base, "img.comicnormal"), Home: home})
}

func silentLast(ctx context.Context, f *fetch.Fetcher) (int, error) {
	_, all, _, err := silentArchive(ctx, f)
	return all, err
}

func silentChapters(ctx context.Context, f *fetch.Fetcher) ([]Chapter, error) {
	_, _, chs, err := silentArchive(ctx, f)
	return chs, err
}

// ChapterOf is the chapter page n is in, "" when it is not known.
func ChapterOf(chs []Chapter, n int) string {
	name := ""
	for _, c := range chs {
		if c.N <= n {
			name = c.Name
		}
	}
	return name
}
