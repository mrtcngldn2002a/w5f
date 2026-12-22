package discover

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math/rand/v2"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"

	"w5f/internal/fetch"
)

// The sources of the Open Shelves, each tried live and chosen with the owner
// on 2026-12-22 (the vault's "10 Yeni Konular ve Mecralar"). The counts are
// of that day.

var halls = []hall{
	{"strange", "Strange tales", "fantastic and uncanny stories, whole, from the magazines that print them", []hallSource{
		wpSource("PodCastle", "https://podcastle.org", "", "categories=1", 1500, 3, "fantasy stories, read aloud there and printed whole"),
		{"Beneath Ceaseless Skies", "https://www.beneath-ceaseless-skies.com/", "literary adventure fantasy, in other worlds than this", 3,
			sitemapPick("https://beneath-ceaseless-skies.com/wp-sitemap.xml", `bcs_story-\d+\.xml$`, `/stories/`, `-pt-[ivx]+-`), nil},
		wpSource("GigaNotoSaurus", "https://giganotosaurus.org", "", "categories=3", 1500, 2, "one long story a month"),
		wpSource("khōréō", "https://www.khoreomag.com", "", "categories=29", 1000, 1, "speculative fiction of migration and diaspora"),
	}},
	{"folklore", "Tales & folklore", "fairy tales, legends and myths, from everywhere", folkSources},
	{"ancient", "The ancient world", "Greece, Rome, Persia and their neighbours: sources, people, things", []hallSource{
		{"Smith's Dictionary of Antiquities", "http://penelope.uchicago.edu/Thayer/E/Roman/Texts/secondary/SMIGRA/home.html",
			"how the Greeks and Romans did things (1875), on LacusCurtius", 2, smithPick, nil},
		{"Livius", "https://www.livius.org/", "people, places, battles and translated sources", 2,
			sitemapPick("https://www.livius.org/sitemap.xml", `sitemap-item\.xml$`, `livius\.org/(articles/(person|battle|concept|legion|religion|people|misc)|sources/content)/`, ``), nil},
		wpSource("Antigone", "https://antigonejournal.com", "", "", 800, 2, "an open forum for Classics: essays by scholars, for everyone"),
	}},
	{"politics", "Politics & theory", "the arguments about how to live together, in their own words", []hallSource{
		{"Marxists Internet Archive", "https://www.marxists.org/archive/index.htm", "the writings of some eight hundred socialists", 2,
			fromIndex("https://www.marxists.org/archive/index.htm", "/archive/", 5), nil},
		{"Online Library of Liberty", "https://oll.libertyfund.org/", "the liberal tradition: essays and introductions", 1,
			sitemapPick("https://oll.libertyfund.org/sitemap.xml", `/reading_room\.xml$`, `libertyfund\.org/`, `/reading-room/?$`), nil},
		{"The Avalon Project", "https://avalon.law.yale.edu/", "treaties, laws, speeches and trials, from Hammurabi on", 2, avalonPick, nil},
	}},
	{"crime", "Crime & disaster", "murders, wrecks, explosions and other things that went wrong", []hallSource{
		wpSource("Damn Interesting", "https://www.damninteresting.com", "", "", 800, 2, "true stories of science, history and misfortune, told well"),
		wpSource("Executed Today", "https://www.executedtoday.com", "", "", 400, 2, "the day's execution, and the history around it"),
		blogSource("Strange Company", "https://strangeco.blogspot.com", 500, 2, "forgotten murders, hauntings and oddities out of old papers"),
		wpSource("CrimeReads", "https://crimereads.com", "", "categories=36569", 900, 2, "essays on true crime"),
	}},
	{"travel", "Voyages & travel", "expeditions told by those who came back, and the roads of today", []hallSource{
		{"Voyages on Project Gutenberg", "https://www.gutenberg.org/ebooks/search/?query=voyages+exploration", "a chapter of a journey: the poles, the deserts, the open sea", 4, voyagePick, nil},
		wpSource("Roads & Kingdoms", "https://roadsandkingdoms.com", "", "categories=6", 600, 2, "reporting and stories from the road"),
		blogSource("Poemas del río Wang", "https://riowang.blogspot.com", 500, 2, "old photographs, lost towns, the Caucasus and the East"),
	}},
	{"everyday", "Kitchen & household", "what people cooked, wore, washed and worried about", []hallSource{
		blogSource("The Old Foodie", "http://www.theoldfoodie.com", 300, 3, "the history of food, a dish at a time"),
		wpSource("Mrs Daffodil Digresses", "https://mrsdaffodildigresses.wordpress.com", "mrsdaffodildigresses.wordpress.com", "", 500, 2, "fashion, servants, mourning and manners, from old papers"),
		wpSource("Cooking in the Archives", "https://rarecooking.com", "rarecooking.com", "", 400, 1, "recipes of 1600–1800, cooked again"),
		wpSource("Roads & Kingdoms: food", "https://roadsandkingdoms.com", "", "categories=3", 500, 2, "what is eaten where, and with whom"),
	}},
	{"medicine", "Medicine & the body", "old cures, odd cases and the history of being ill", []hallSource{
		wpSource("Thomas Morris", "https://www.thomas-morris.uk", "", "", 350, 3, "the strangest cases of the old medical journals"),
		wpSource("Nursing Clio", "https://nursingclio.org", "", "categories=5", 900, 2, "essays on the history of medicine and the body"),
		wpSource("Circulating Now", "https://circulatingnow.nlm.nih.gov", "", "", 600, 2, "from the National Library of Medicine's collections"),
	}},
	{"language", "Words & languages", "where words come from, and what people do with them", []hallSource{
		wpSource("Languagehat", "https://languagehat.com", "", "", 300, 2, "languages, translation and etymology, daily since 2002"),
		wpSource("Sentence first", "https://stancarey.wordpress.com", "stancarey.wordpress.com", "", 400, 2, "an Irishman's blog about the English language"),
		wpSource("Strong Language", "https://stronglang.wordpress.com", "stronglang.wordpress.com", "", 500, 1, "a sweary blog about swearing, by linguists"),
	}},
	{"arts", "Music, film & building", "a song, a film or a building, looked at for a long time", []hallSource{
		wpSource("Pushing Ahead of the Dame", "https://bowiesongs.wordpress.com", "bowiesongs.wordpress.com", "", 500, 2, "David Bowie, song by song"),
		wpSource("Observations on Film Art", "https://www.davidbordwell.net/blog", "", "", 900, 2, "David Bordwell and Kristin Thompson on how films work"),
		wpSource("BLDGBLOG", "https://bldgblog.com", "", "", 400, 2, "architecture, ruins, tunnels and imagined cities"),
	}},
	{"war", "War, money & power", "armies, economies and what they were for", []hallSource{
		wpSource("A Collection of Unmitigated Pedantry", "https://acoup.blog", "", "categories=12763", 1500, 3, "how armies, iron, bread and cities worked, by a historian"),
		wpSource("War on the Rocks", "https://warontherocks.com", "", "", 1000, 2, "strategy and defence, argued by those who do it"),
		wpSource("Econlib", "https://www.econlib.org", "", "", 700, 1, "economists thinking aloud"),
	}},
	{"stage", "Scripts & plays", "films, plays and old radio, as they were written to be performed", []hallSource{
		{"Film scripts on IMSDb", "https://imsdb.com/all-scripts.html", "some thirteen hundred screenplays, from first drafts to shooting scripts", 3, filmPick, nil},
		{"Plays on Project Gutenberg", playsTarget, "four hundred and more whole plays, from Aeschylus to O'Neill", 3, playPick, nil},
		{"Generic Radio Workshop", "https://www.genericradio.com/library", "old radio, transcribed: Suspense, Quiet Please, X Minus One, Dragnet", 3, radioPick, nil},
		{"Plays on Wikisource", "https://en.wikisource.org/wiki/Portal:Plays", "translations and one-act plays out of old books and magazines", 1, wikisourcePlayPick, nil},
	}},
	{webcomicsKey, "Web comics", "strips and long stories drawn for the screen, each from its own site", webcomicSources()},
	{listenKey, "Read aloud & old radio", "books and plays to be heard, with their text beside them where there is one", listenSources()},
	{"maps", "Maps & diagrams", "the world and its machines, drawn so that they can be read", []hallSource{
		{"Featured maps on Commons", "https://commons.wikimedia.org/wiki/Category:Featured_maps", "the best old maps there, as its people chose them", 2, commonsCategory("Featured_maps"), nil},
		{"Featured diagrams on Commons", "https://commons.wikimedia.org/wiki/Category:Featured_diagrams", "cutaways, anatomies, volcanoes and engines, labelled", 2, commonsCategory("Featured_diagrams"), nil},
		{"Leventhal Map Center", "https://collections.leventhalmap.org/", "fifteen thousand maps lent by Boston: cities, coasts, wars and railways", 3, leventhalPick, nil},
	}},
}

var folkSources = []hallSource{
	wpSource("Fairytalez", "https://fairytalez.com", "", "", 400, 3, "three thousand folk and fairy tales, by teller and by country"),
	{"Ashliman folktexts", folkloreSites[0].start, "folktales by type, with their variants", 1, pickOfSite(folkloreSites[0]), nil},
	{"Theoi", folkloreSites[1].start, "the gods, heroes and monsters of Greece, with the sources", 1, pickOfSite(folkloreSites[1]), nil},
}

// pickOfSite draws from one site of a family's list.
func pickOfSite(s site) func(context.Context, Env) (string, string, error) {
	return func(ctx context.Context, env Env) (string, string, error) {
		if s.name == "Theoi" {
			return theoiPick(ctx, env.Fetcher, s.start)
		}
		return descend(ctx, env.Fetcher, s.start, 4)
	}
}

// --- lists of posts ---

// wpComAPI is where wordpress.com answers for the blogs it keeps: they have
// no REST API at their own addresses.
var wpComAPI = "https://public-api.wordpress.com/wp/v2/sites/"

// postWindow are the posts next to each other that a draw looks through for
// one long enough: most blogs are notices and links between their essays.
const postWindow = 6

// reFiller: posts that are a blog's housekeeping, not its writing.
var reFiller = regexp.MustCompile(`(?i)\b(link ?love|link dump|clipping of the day|open thread|gap week|fireside|sunday morning medicine|call for|submissions?|giveaway|` +
	`announc\w+|metacast|subscription|now available|welcome to|housekeeping|podcasts? you)\b|^(links|thanks|update)\b`)

type post struct {
	href, title string
	words       int
	at          time.Time
}

// longPost is a random post of those with at least min words that are not
// filler.
func longPost(posts []post, min int) (post, bool) {
	var ok []post
	for _, p := range posts {
		if p.words >= min && p.href != "" && !reFiller.MatchString(p.title) && !reNotWhole.MatchString(p.title) {
			ok = append(ok, p)
		}
	}
	if len(ok) == 0 {
		return post{}, false
	}
	return pick(ok), true
}

// pickLong draws windows of posts, up to three, until one holds a long post.
func pickLong(min int, window func() ([]post, error)) (string, string, error) {
	var err error
	for range 3 {
		var ps []post
		if ps, err = window(); err != nil {
			return "", "", err
		}
		if p, ok := longPost(ps, min); ok {
			return p.href, p.title, nil
		}
	}
	return "", "", errors.New("only short posts drawn")
}

// wpSource is a WordPress blog: a random post of at least min words, of those
// the filter keeps, and its newest. com is its name at wordpress.com when the
// API is there.
func wpSource(name, base, com, filter string, min, weight int, what string) hallSource {
	return hallSource{name, base + "/", what, weight,
		func(ctx context.Context, env Env) (string, string, error) {
			list := wpList(base, com, filter)
			total, err := wpTotal(ctx, env.Fetcher, list)
			if err != nil {
				return "", "", err
			}
			return pickLong(min, func() ([]post, error) {
				pages := (total + postWindow - 1) / postWindow
				b, _, err := rawDo(ctx, env.Fetcher, "GET",
					fmt.Sprintf("%sper_page=%d&page=%d&_fields=link,title,content", list, postWindow, 1+rand.IntN(pages)), nil, nil)
				if err != nil {
					return nil, err
				}
				return wpPosts(b)
			})
		},
		func(ctx context.Context, env Env) ([]hallPost, error) {
			b, err := listed(ctx, env.Fetcher, fmt.Sprintf("%sper_page=%d&_fields=link,title,date_gmt", wpList(base, com, filter), latestAsk))
			if err != nil {
				return nil, err
			}
			ps, err := wpPosts(b)
			return newest(ps), err
		}}
}

// wpList is the address of a blog's list of posts, open for more parameters.
func wpList(base, com, filter string) string {
	list := base + "/wp-json/wp/v2/posts?"
	if com != "" {
		list = wpComAPI + com + "/posts?"
	}
	if filter != "" {
		list += filter + "&"
	}
	return list
}

// wpTotal is how many posts a list has, asked once.
func wpTotal(ctx context.Context, f *fetch.Fetcher, list string) (int, error) {
	wpTotalsMu.Lock()
	total := wpTotals[list]
	wpTotalsMu.Unlock()
	if total > 0 {
		return total, nil
	}
	_, h, err := rawDo(ctx, f, "GET", list+"per_page=1&_fields=id", nil, nil)
	if err != nil {
		return 0, err
	}
	if total, _ = strconv.Atoi(h.Get("X-WP-Total")); total <= 0 {
		return 0, errors.New("the REST API does not say how many posts")
	}
	wpTotalsMu.Lock()
	wpTotals[list] = total
	wpTotalsMu.Unlock()
	return total, nil
}

func wpPosts(b []byte) ([]post, error) {
	var raw []struct {
		Link  string `json:"link"`
		Date  string `json:"date_gmt"`
		Title struct {
			Rendered string `json:"rendered"`
		} `json:"title"`
		Content struct {
			Rendered string `json:"rendered"`
		} `json:"content"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	var out []post
	for _, r := range raw {
		at, _ := time.Parse("2006-01-02T15:04:05", r.Date)
		out = append(out, post{r.Link, cleanTitle(r.Title.Rendered), len(strings.Fields(stripTags(r.Content.Rendered))), at})
	}
	return out, nil
}

var (
	blogTotals   = map[string]int{}
	blogTotalsMu sync.Mutex
)

// blogSource is a Blogger blog, whose feed counts its posts and gives any
// stretch of them.
func blogSource(name, base string, min, weight int, what string) hallSource {
	return hallSource{name, base + "/", what, weight,
		func(ctx context.Context, env Env) (string, string, error) {
			blogTotalsMu.Lock()
			total := blogTotals[base]
			blogTotalsMu.Unlock()
			if total == 0 {
				b, _, err := rawDo(ctx, env.Fetcher, "GET", base+"/feeds/posts/summary?alt=json&max-results=1", nil, nil)
				if err != nil {
					return "", "", err
				}
				if _, total, err = blogPosts(b); err != nil {
					return "", "", err
				}
				if total == 0 {
					return "", "", errors.New("the feed does not say how many posts")
				}
				blogTotalsMu.Lock()
				blogTotals[base] = total
				blogTotalsMu.Unlock()
			}
			return pickLong(min, func() ([]post, error) {
				b, _, err := rawDo(ctx, env.Fetcher, "GET", fmt.Sprintf("%s/feeds/posts/default?alt=json&max-results=%d&start-index=%d",
					base, postWindow, 1+rand.IntN(total)), nil, nil)
				if err != nil {
					return nil, err
				}
				ps, _, err := blogPosts(b)
				return ps, err
			})
		},
		func(ctx context.Context, env Env) ([]hallPost, error) {
			b, err := listed(ctx, env.Fetcher, fmt.Sprintf("%s/feeds/posts/summary?alt=json&max-results=%d", base, latestAsk))
			if err != nil {
				return nil, err
			}
			ps, _, err := blogPosts(b)
			return newest(ps), err
		}}
}

// blogPosts reads a Blogger feed: its posts, and how many the blog has.
func blogPosts(b []byte) ([]post, int, error) {
	type text struct {
		T string `json:"$t"`
	}
	var raw struct {
		Feed struct {
			Total text `json:"openSearch$totalResults"`
			Entry []struct {
				Title     text `json:"title"`
				Content   text `json:"content"`
				Published text `json:"published"`
				Link      []struct{ Rel, Href string }
			}
		}
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, 0, err
	}
	var out []post
	for _, e := range raw.Feed.Entry {
		p := post{title: cleanTitle(e.Title.T), words: len(strings.Fields(stripTags(e.Content.T)))}
		p.at, _ = time.Parse(time.RFC3339, e.Published.T)
		for _, l := range e.Link {
			if l.Rel == "alternate" {
				p.href = l.Href
			}
		}
		out = append(out, p)
	}
	total, _ := strconv.Atoi(raw.Feed.Total.T)
	return out, total, nil
}

// listed reads a list by date through the page cache, so a subject opens
// offline too.
func listed(ctx context.Context, f *fetch.Fetcher, raw string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	resp, err := f.Get(ctx, u, fetch.Options{})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func newest(ps []post) []hallPost {
	var out []hallPost
	for _, p := range ps {
		if p.href != "" && p.title != "" && !p.at.IsZero() && !reFiller.MatchString(p.title) && len(out) < latestEach {
			out = append(out, hallPost{href: p.href, title: p.title, at: p.at})
		}
	}
	return out
}

// --- sites of their own shape ---

// thayer is the root LacusCurtius's links are given from (its pages name it
// as their base). Its certificate ran out, so it is read over plain http.
var thayer = "http://penelope.uchicago.edu/Thayer/"

const smithPath = "E/Roman/Texts/secondary/SMIGRA*/"

// smithPick takes an article of Smith's Dictionary of Greek and Roman
// Antiquities: a letter's list, then one of its articles.
func smithPick(ctx context.Context, env Env) (string, string, error) {
	letter := pick(strings.Split("ABCDEFGHILMNOPQRSTUV", ""))
	gq, _, err := get(ctx, env.Fetcher, thayer+smithPath+letter+".html")
	if err != nil {
		return "", "", err
	}
	type entry struct{ href, title string }
	var es []entry
	seen := map[string]bool{}
	gq.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
		href, _, _ := strings.Cut(strings.TrimSpace(a.AttrOr("href", "")), "#")
		name := strings.TrimSuffix(path.Base(href), ".html")
		if !strings.HasPrefix(href, smithPath) || len(name) < 2 || seen[href] || strings.Contains(name, "Britannica") {
			return
		}
		seen[href] = true
		es = append(es, entry{thayer + href, strings.ReplaceAll(name, "_", " ")})
	})
	if len(es) == 0 {
		return "", "", errors.New("no articles under " + letter)
	}
	e := pick(es)
	return e.href, e.title, nil
}

// avalonMenus are the Avalon Project's lists of documents by age.
var (
	avalonBase  = "https://avalon.law.yale.edu/subject_menus/"
	avalonMenus = []string{"ancient.asp", "medieval.asp", "15th.asp", "16th.asp", "17th.asp", "18th.asp", "19th.asp", "20th.asp"}
	reAvalonDoc = regexp.MustCompile(`^/(ancient|medieval|\d\dth_century)/[^/]+\.asp$`)
)

func avalonPick(ctx context.Context, env Env) (string, string, error) {
	return listPick(ctx, env.Fetcher, avalonBase+pick(avalonMenus), "a[href]", func(u *url.URL) bool {
		return reAvalonDoc.MatchString(u.Path) && !strings.Contains(u.Path, "menu")
	})
}

// voyages are journeys told by those who made them, on Project Gutenberg
// (each number checked against its catalogue, 2026-12-22).
var voyages = []struct {
	n    int
	what string
}{
	{14363, "The Worst Journey in the World — Apsley Cherry-Garrard"},
	{11579, "Scott's Last Expedition — Robert Falcon Scott"},
	{5199, "South — Ernest Shackleton"},
	{6137, "The Home of the Blizzard — Douglas Mawson"},
	{30197, "Farthest North, Vol. I — Fridtjof Nansen"},
	{34120, "Farthest North, Vol. II — Fridtjof Nansen"},
	{4229, "The South Pole — Roald Amundsen"},
	{944, "The Voyage of the Beagle — Charles Darwin"},
	{6317, "Sailing Alone Around the World — Joshua Slocum"},
	{2055, "Two Years Before the Mast — Richard Henry Dana"},
	{2512, "The Cruise of the Snark — Jack London"},
	{5266, "Travels in the Interior of Africa — Mungo Park"},
	{5891, "Travels in West Africa — Mary Kingsley"},
	{5157, "How I Found Livingstone — Henry M. Stanley"},
	{1039, "Missionary Travels and Researches in South Africa — David Livingstone"},
	{4657, "Personal Narrative of a Pilgrimage to Al-Madinah & Meccah — Richard Burton"},
	{6886, "First Footsteps in East Africa — Richard Burton"},
	{2530, "The Malay Archipelago, Vol. I — Alfred Russel Wallace"},
	{2539, "The Malay Archipelago, Vol. II — Alfred Russel Wallace"},
	{2440, "The Naturalist on the River Amazons — Henry Walter Bates"},
	{11746, "Through the Brazilian Wilderness — Theodore Roosevelt"},
	{8159, "Wanderings in South America — Charles Waterton"},
	{2184, "Unbeaten Tracks in Japan — Isabella Bird"},
	{755, "A Lady's Life in the Rocky Mountains — Isabella Bird"},
	{8082, "Canyons of the Colorado — John Wesley Powell"},
	{41234, "Scrambles Amongst the Alps — Edward Whymper"},
	{68898, "Journey to Lhasa and Central Tibet — Sarat Chandra Das"},
	{33129, "Incidents of Travel in Yucatan, Vol. I — John L. Stephens"},
	{10636, "The Travels of Marco Polo, Vol. I"},
}

// voyagePick opens a chapter of a voyage.
func voyagePick(ctx context.Context, env Env) (string, string, error) {
	var errs []string
	for n, i := range rand.Perm(len(voyages)) {
		if n == 3 {
			break
		}
		v := voyages[i]
		body, err := pgBody(ctx, env.Fetcher, v.n)
		if err != nil {
			if ctx.Err() != nil {
				return "", "", ctx.Err()
			}
			errs = append(errs, fmt.Sprintf("%d: %v", v.n, err))
			continue
		}
		chapters := pgChapters(body)
		if len(chapters) == 0 {
			errs = append(errs, fmt.Sprintf("%d: no chapters found", v.n))
			continue
		}
		c := pick(chapters)
		return "w5f:discover/gutenberg?" + url.Values{"n": {strconv.Itoa(v.n)}, "at": {c.id}, "t": {c.title}, "ch": {"1"}}.Encode(),
			html.UnescapeString(c.title) + " (" + v.what + ")", nil
	}
	return "", "", errors.New(strings.Join(errs, "; "))
}
