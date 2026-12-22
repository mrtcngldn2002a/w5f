package comics

import (
	"errors"
	"strconv"

	"w5f/internal/doc"
	"w5f/internal/webcomic"
)

// webRoute opens a web comic of the Open Shelves in the viewer
// (w5f:comics/web/<comic>/<page>).
func webRoute(env Env, key, page string) (*doc.Document, error) {
	c := webcomic.ByKey(key)
	n, err := strconv.Atoi(page)
	if c == nil || err != nil || n < 1 {
		return nil, errors.New("bad web comic address")
	}
	return viewed(env, ViewRequest{Web: key, Page: n, Title: c.Name}, "w5f:halls/webcomics/"+key)
}
