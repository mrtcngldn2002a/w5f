package listen

import (
	_ "embed"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

// Old radio: series kept by the Internet Archive, played from there. Whose
// they are is not clear for all of them; the owner chose to hear them where
// they are, without keeping them (2026-12-22, as with IMSDb's scripts).

// Series is a radio series.
type Series struct {
	Key  string
	Name string
	What string
	Kind string // the heading it is listed under
	Item string // the Archive's
	Eps  []Episode
}

// Episode is one evening of a series.
type Episode struct {
	File   string
	Title  string
	Date   string // 1955-05-08, or ""
	Secs   int
	Script string // its transcript at Generic Radio Workshop, or ""
	Other  bool   // the transcript is of the same play on another evening
}

// Kinds are the headings, in their order.
var Kinds = []string{"The strange and the far", "Horror and suspense", "Plays and great books", "Detectives", "The West"}

var seriesList = []Series{
	{Key: "xminusone", Name: "X Minus One", What: "science fiction out of the magazines: Bradbury, Asimov, Sheckley, Leinster", Kind: Kinds[0]},
	{Key: "dimensionx", Name: "Dimension X", What: "its forerunner, and the first grown-up science fiction on the air", Kind: Kinds[0]},
	{Key: "quietplease", Name: "Quiet, Please", What: "Wyllis Cooper's soft-spoken ghost stories, told by the one it happened to", Kind: Kinds[0]},
	{Key: "columbia", Name: "Columbia Workshop", What: "radio as an experiment: verse plays, sound for its own sake, Corwin and MacLeish", Kind: Kinds[0]},
	{Key: "radioworkshop", Name: "CBS Radio Workshop", What: "the experiment again, twenty years on; it opens with Brave New World, told by Huxley", Kind: Kinds[0]},
	{Key: "suspense", Name: "Suspense", What: "twenty years of thrillers played by film stars, each well calculated to keep you in it", Kind: Kinds[1]},
	{Key: "escape", Name: "Escape", What: "adventures with no way out: Wells, Conrad, Poe, Leiningen and his ants", Kind: Kinds[1]},
	{Key: "lightsout", Name: "Lights Out", What: "Arch Oboler's midnight horrors, to be heard in the dark", Kind: Kinds[1]},
	{Key: "innersanctum", Name: "Inner Sanctum Mysteries", What: "the creaking door, and murder with a joke in its mouth", Kind: Kinds[1]},
	{Key: "weirdcircle", Name: "The Weird Circle", What: "Poe, the Brontës, Hawthorne and Le Fanu, in half an hour each", Kind: Kinds[1]},
	{Key: "darkfantasy", Name: "Dark Fantasy", What: "one winter of horror from Oklahoma City", Kind: Kinds[1]},
	{Key: "halloffantasy", Name: "The Hall of Fantasy", What: "the supernatural, where it usually wins", Kind: Kinds[1]},
	{Key: "mysterioustraveler", Name: "The Mysterious Traveler", What: "tales told by a stranger in your railway carriage", Kind: Kinds[1]},
	{Key: "whistler", Name: "The Whistler", What: "murderers from the inside, and the one thing they forgot", Kind: Kinds[1]},
	{Key: "mercury", Name: "The Mercury Theatre on the Air", What: "Orson Welles's summer of 1938: Dracula, Treasure Island, The War of the Worlds", Kind: Kinds[2]},
	{Key: "campbell", Name: "The Campbell Playhouse", What: "Welles with a sponsor: novels and plays, an hour each", Kind: Kinds[2]},
	{Key: "university", Name: "NBC University Theatre", What: "a course in the novel, played: Hemingway, Austen, Orwell, Huxley", Kind: Kinds[2]},
	{Key: "theatreroyal", Name: "Theatre Royal", What: "Pushkin, Gogol, Dickens and Wells, with Laurence Olivier as the host", Kind: Kinds[2]},
	{Key: "sherlock", Name: "Sherlock Holmes", What: "Basil Rathbone and Nigel Bruce, from Baker Street", Kind: Kinds[3]},
	{Key: "marlowe", Name: "The Adventures of Philip Marlowe", What: "Chandler's detective, hard-boiled for the ear", Kind: Kinds[3]},
	{Key: "nerowolfe", Name: "The New Adventures of Nero Wolfe", What: "Sydney Greenstreet as the detective who will not leave his orchids", Kind: Kinds[3]},
	{Key: "johnnydollar", Name: "Yours Truly, Johnny Dollar", What: "an insurance investigator and his expense account", Kind: Kinds[3]},
	{Key: "patnovak", Name: "Pat Novak for Hire", What: "Jack Webb on the San Francisco waterfront, in similes", Kind: Kinds[3]},
	{Key: "dragnet", Name: "Dragnet", What: "police work by the clock, from the files of Los Angeles", Kind: Kinds[3]},
	{Key: "blackmuseum", Name: "The Black Museum", What: "Orson Welles among the objects Scotland Yard kept", Kind: Kinds[3]},
	{Key: "gunsmoke", Name: "Gunsmoke", What: "Dodge City for grown-ups: tired, and seldom just", Kind: Kinds[4]},
	{Key: "sixshooter", Name: "The Six Shooter", What: "James Stewart as a gentle man with a name for shooting", Kind: Kinds[4]},
	{Key: "fortlaramie", Name: "Fort Laramie", What: "the cavalry's dull and dangerous days", Kind: Kinds[4]},
}

// radio.tsv: scripts/radio_index.py makes it from the Archive's lists.
//
//go:embed radio.tsv
var radioTSV string

// Radio is every series with its episodes, in the order they are listed.
var Radio = sync.OnceValue(func() []Series {
	by := map[string]*Series{}
	out := append([]Series(nil), seriesList...)
	for i := range out {
		by[out[i].Key] = &out[i]
	}
	var s *Series
	for _, l := range strings.Split(strings.TrimSpace(radioTSV), "\n") {
		f := strings.Split(strings.TrimRight(l, "\r"), "\t")
		if key, ok := strings.CutPrefix(f[0], "#"); ok && len(f) == 2 {
			if s = by[key]; s != nil {
				s.Item = f[1]
			}
			continue
		}
		if s == nil || len(f) != 5 {
			continue
		}
		secs, _ := strconv.Atoi(f[3])
		script, other := strings.CutSuffix(f[4], "~")
		s.Eps = append(s.Eps, Episode{File: f[0], Title: f[1], Date: f[2], Secs: secs, Script: script, Other: other})
	}
	return out
})

// SeriesList names the series, without their episodes.
func SeriesList() []Series { return seriesList }

// SeriesByKey is a series, or nil.
func SeriesByKey(key string) *Series {
	l := Radio()
	for i := range l {
		if l[i].Key == key {
			return &l[i]
		}
	}
	return nil
}

// Home is where the Archive keeps the series.
func (s *Series) Home() string { return "https://archive.org/details/" + s.Item }

// Years are the first and last year heard, "1955–58".
func (s *Series) Years() string {
	lo, hi := "", ""
	for _, e := range s.Eps {
		if len(e.Date) < 4 {
			continue
		}
		y := e.Date[:4]
		if lo == "" || y < lo {
			lo = y
		}
		if y > hi {
			hi = y
		}
	}
	if lo == hi {
		return lo
	}
	return lo + "–" + hi[2:]
}

// Track is episode n (from 0) as the player takes it.
func (s *Series) Track(n int) Track {
	e := s.Eps[n]
	return Track{Title: e.Title, URL: "https://archive.org/download/" + s.Item + "/" + url.PathEscape(e.File), Secs: e.Secs}
}

// Hit is an episode found by its title.
type Hit struct {
	Series *Series
	N      int
}

// FindRadio looks for episodes whose title and series hold all the words.
func FindRadio(words string) []Hit {
	ws := strings.Fields(strings.ToLower(reNotWord.ReplaceAllString(words, " ")))
	if len(ws) == 0 {
		return nil
	}
	var out []Hit
	l := Radio()
	for i := range l {
		for n, e := range l[i].Eps {
			in := strings.ToLower(e.Title)
			whole, title := true, false
			for _, w := range ws {
				t := strings.Contains(in, w)
				title = title || t
				whole = whole && (t || strings.Contains(strings.ToLower(l[i].Name), w))
			}
			if whole && title { // a series' name alone would list all of it
				out = append(out, Hit{&l[i], n})
			}
		}
	}
	return out
}
