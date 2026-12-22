package discover

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"regexp"
	"strings"

	"w5f/internal/fetch"
)

// Maps and diagrams (Y3, the owner, 2026-12-22): pictures to read, on plate
// pages like the museums' (plates.go). Commons keeps lists of the maps and
// the diagrams its people chose as its best; the Leventhal Map Center in
// Boston lends fifteen thousand maps, of which only those free of
// restrictions are drawn.

// reTranslated: a diagram's translations ("Snail diagram-fr.svg"); the
// English one, or the one without a language, is drawn.
var reTranslated = regexp.MustCompile(`(?i)[-_ (]([a-z]{2}|pt-br|zh-hans|zh-hant)\)?\.svg$`)

// commonsCategory draws a picture of a small category of Commons, read whole.
func commonsCategory(category string) func(context.Context, Env) (string, string, error) {
	return func(ctx context.Context, env Env) (string, string, error) {
		q := url.Values{"action": {"query"}, "list": {"categorymembers"}, "format": {"json"},
			"cmtitle": {"Category:" + category}, "cmtype": {"file"}, "cmlimit": {"500"}}
		var r struct {
			Query struct {
				Members []struct {
					Title string `json:"title"`
				} `json:"categorymembers"`
			} `json:"query"`
		}
		if err := getJSON(ctx, env.Fetcher, commonsAPI+"?"+q.Encode(), nil, &r); err != nil {
			return "", "", err
		}
		var ok []string
		for _, m := range r.Query.Members {
			if commonsDrawn(m.Title) {
				ok = append(ok, m.Title)
			}
		}
		if len(ok) == 0 {
			return "", "", errors.New("nothing in " + category)
		}
		t := pick(ok)
		return plateTarget("commons", t), commonsName(t), nil
	}
}

// commonsDrawn: a still picture, in English or in no language.
func commonsDrawn(title string) bool {
	low := strings.ToLower(title)
	if !strings.HasSuffix(low, ".jpg") && !strings.HasSuffix(low, ".jpeg") && !strings.HasSuffix(low, ".png") && !strings.HasSuffix(low, ".svg") {
		return false
	}
	m := reTranslated.FindStringSubmatch(low)
	return m == nil || m[1] == "en"
}

var leventhalSite = "https://collections.leventhalmap.org"

// leventhalPage is how many maps a draw looks through for a free one.
const leventhalPage = 20

type leventhalMap struct {
	ID    string `json:"id"`
	Attrs struct {
		Title    string   `json:"title_info_primary_tsi"`
		Subtitle string   `json:"title_info_primary_subtitle_tsi"`
		Dates    []string `json:"date_tsim"`
		Names    []string `json:"name_tsim"`
		Notes    []string `json:"note_tsim"`
		Abstract string   `json:"abstract_tsi"`
		Scale    []string `json:"scale_tsim"`
		Extent   string   `json:"extent_tsi"`
		Places   []string `json:"subject_geographic_sim"`
		Lender   []string `json:"physical_location_ssim"`
		Reuse    string   `json:"reuse_allowed_ssi"`
		Rights   string   `json:"rights_ss"`
		Image    string   `json:"exemplary_image_ssi"`
		Genres   []string `json:"genre_specific_ssim"`
	} `json:"attributes"`
}

func (m leventhalMap) free() bool {
	return m.Attrs.Reuse == "no restrictions" && m.Attrs.Image != "" && m.Attrs.Title != ""
}

func leventhalPick(ctx context.Context, env Env) (string, string, error) {
	type answer struct {
		Meta struct {
			Pages struct {
				Total int `json:"total_pages"`
			} `json:"pages"`
		} `json:"meta"`
		Data []leventhalMap `json:"data"`
	}
	base := fmt.Sprintf("%s/search.json?per_page=%d&page=", leventhalSite, leventhalPage)
	off, err := randomOffset(base, func() (int, error) {
		var a answer
		err := getJSON(ctx, env.Fetcher, base+"1", nil, &a)
		return a.Meta.Pages.Total, err
	})
	if err != nil {
		return "", "", err
	}
	var a answer
	if err := getJSON(ctx, env.Fetcher, fmt.Sprintf("%s%d", base, off+1), nil, &a); err != nil {
		return "", "", err
	}
	// The maps of a page are neighbours in the library; insurance surveys of
	// single mills are passed over while there is anything else.
	var ok, surveys []leventhalMap
	for _, m := range a.Data {
		switch {
		case !m.free():
		case strings.Contains(strings.ToLower(strings.Join(m.Attrs.Genres, " ")), "insurance"):
			surveys = append(surveys, m)
		default:
			ok = append(ok, m)
		}
	}
	if len(ok) == 0 {
		ok = surveys
	}
	if len(ok) == 0 {
		return "", "", errors.New("no free map on this page of the library")
	}
	m := ok[rand.IntN(len(ok))]
	return plateTarget("leventhal", m.ID), m.Attrs.Title, nil
}

func leventhalPlate(ctx context.Context, f *fetch.Fetcher, id string) (plate, error) {
	home := leventhalSite + "/search/" + url.PathEscape(id)
	var r struct {
		Data leventhalMap `json:"data"`
	}
	if err := getJSON(ctx, f, home+".json", nil, &r); err != nil {
		return plate{}, err
	}
	a := r.Data.Attrs
	if a.Image == "" {
		return plate{}, errors.New("no picture")
	}
	return plate{
		title:  joinNonEmpty(": ", a.Title, a.Subtitle),
		byline: joinNonEmpty(" · ", strings.Join(a.Names, ", "), strings.Join(a.Dates, ", "), "Leventhal Map & Education Center"),
		image:  "https://iiif.digitalcommonwealth.org/iiif/2/" + url.PathEscape(a.Image) + "/full/1024,/0/default.jpg",
		alt:    "a map: " + a.Title,
		paras:  append(htmlParas(a.Abstract), a.Notes...),
		facts: facts("Scale", strings.Join(a.Scale, "; "), "Size", a.Extent, "Place", strings.Join(a.Places, ", "),
			"Lent by", strings.Join(a.Lender, ", "), "Rights", a.Rights),
		home: home, homeTx: "This map at the Leventhal Center, to look at up close",
	}, nil
}
