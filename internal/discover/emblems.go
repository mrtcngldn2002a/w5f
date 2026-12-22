package discover

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"w5f/internal/fetch"
)

func init() { families = append(families, emblems{}) }

// emblems: symbols and what they have meant (the owner, 2026-12-07: "the
// Ouroboros, and symbols like it"): the serpent eating its tail, the
// caduceus, the seal of Solomon, the alchemists' signs, the knots and wheels
// of the East. Drawn into Deep random.
// The desk's "symbols" shelf is another thing: Miller's dream dictionary.
type emblems struct{}

var emblemSources = []litSource{
	{"Wikipedia", 3, emblemPick},
	{"Wikipedia categories", 1, emblemCategoryPick},
}

func (emblems) Name() string { return "emblems" }
func (emblems) sources() int { return len(emblemSources) }

func (emblems) Draw(ctx context.Context, env Env) (Draw, error) {
	return drawWeighted(ctx, env, "emblems", emblemSources)
}

const wikiBase = "https://en.wikipedia.org/wiki/"

// emblemArticles are symbols with an article of their own, chosen by hand:
// the old and much-read ones, across traditions.
var emblemArticles = []string{
	// Serpents, circles, cycles
	"Ouroboros", "Caduceus", "Rod of Asclepius", "Nehushtan", "Taijitu", "Ensō", "Wheel of the Year",
	"Triskelion", "Triquetra", "Spiral", "Labyrinth", "Mandala", "Sri Yantra", "Bindu (symbol)", "Urna",
	"Endless knot", "Dharmachakra", "Celtic knot", "Sun cross", "Overlapping circles grid", "Vesica piscis",
	// Egypt and the Near East
	"Ankh", "Eye of Horus", "Djed", "Was-sceptre", "Scarab (artifact)", "Shen ring", "Uraeus",
	"Winged sun", "Faravahar", "Lamassu", "Tree of life", "Star and crescent",
	// Signs of protection and the eye
	"Hamsa", "Nazar (amulet)", "Eye of Providence", "Evil eye", "Apotropaic magic", "Hexafoil",
	// Stars, seals, figures
	"Pentagram", "Hexagram", "Seal of Solomon", "Unicursal hexagram", "Enneagram (geometry)",
	"Squaring the circle", "Monas Hieroglyphica", "Sigil", "Sefirot",
	// Alchemy and Hermeticism
	"Alchemical symbol", "Rebis", "Philosopher's stone", "Magnum opus (alchemy)",
	"Azoth", "Classical planet", "Planetary symbols", "Rose Cross", "Emerald Tablet",
	// Christian and medieval
	"Chi Rho", "Ichthys", "Agnus Dei", "Sacred Heart", "Tetramorph",
	"Mandorla", "Memento mori", "Vanitas", "Danse macabre", "Green Man", "Wheel of Fortune (medieval)",
	"Hand of Glory", "Sheela na gig", "Phoenix (mythology)", "Unicorn",
	// Northern Europe
	"Valknut", "Yggdrasil", "Vegvísir", "Mjölnir", "Troll cross", "Triple Goddess (Neopaganism)",
	// Asia and the Turkic world
	"Sacred lotus in religious art", "Om", "Swastika", "Tomoe", "Yin and yang",
	"Tamga", "Kut (mythology)", "Asena", "Double-headed eagle", "Simurgh", "Ashtamangala",
	// Old things that hold meaning
	"Labrys", "Thyrsus", "Cornucopia", "Horns of Consecration", "Gorgons", "Omphalos",
	"Keys of Heaven", "Hourglass", "Crossroads (folklore)", "Axis mundi", "Cosmic egg", "Serpent symbolism",
}

// emblemPick is an article of the list.
func emblemPick(_ context.Context, _ Env) (string, string, error) {
	t := pick(emblemArticles)
	return wikiBase + url.PathEscape(strings.ReplaceAll(t, " ", "_")), t, nil
}

// emblemCategories reach further than the list: a page of one of them.
var emblemCategories = []string{
	"Religious symbols", "Magic symbols", "Alchemical symbols",
	"Amulets", "Christian symbols", "Buddhist symbols", "Hindu symbols",
	"Ancient Egyptian symbols", "Heraldic charges", "Islamic symbols",
}

// emblemCategoryPick is a page of a category drawn at random (its articles,
// not its subcategories, files or the category's own list pages).
func emblemCategoryPick(ctx context.Context, env Env) (string, string, error) {
	cat := pick(emblemCategories)
	titles, err := categoryPages(ctx, env.Fetcher, cat)
	if err != nil {
		return "", "", err
	}
	if len(titles) == 0 {
		return "", "", errors.New("no pages in Category:" + cat)
	}
	t := pick(titles)
	return wikiBase + url.PathEscape(strings.ReplaceAll(t, " ", "_")), t + " (" + cat + ")", nil
}

func categoryPages(ctx context.Context, f *fetch.Fetcher, cat string) ([]string, error) {
	if f == nil {
		return nil, errors.New("no fetcher")
	}
	q := url.Values{"action": {"query"}, "list": {"categorymembers"}, "cmtitle": {"Category:" + cat},
		"cmtype": {"page"}, "cmnamespace": {"0"}, "cmlimit": {"500"}, "format": {"json"}}
	u, _ := url.Parse("https://en.wikipedia.org/w/api.php?" + q.Encode())
	resp, err := f.Get(ctx, u, fetch.Options{})
	if err != nil {
		return nil, err
	}
	var r struct {
		Query struct {
			Members []struct {
				Title string `json:"title"`
			} `json:"categorymembers"`
		} `json:"query"`
	}
	if err := json.Unmarshal(resp.Body, &r); err != nil {
		return nil, err
	}
	var out []string
	for _, m := range r.Query.Members {
		if t := m.Title; !strings.HasPrefix(t, "List of") && !strings.HasPrefix(t, "Lists of") {
			out = append(out, t)
		}
	}
	return out, nil
}
