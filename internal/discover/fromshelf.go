package discover

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"w5f/internal/doc"
)

// The Open Shelves draw from Deep random's shelves one by name, beside the
// shuffle bag: the bag, the pages drawn ahead and the pages shown stay Deep
// random's own.

// FromShelf draws a page from the shelf a name gives, opens it and asks the
// reading-matter judge; a failing draw or a page turned away is tried again,
// up to tries draws.
func FromShelf(ctx context.Context, env Env, name string, tries int) (Draw, *doc.Document, error) {
	var f Family
	for _, c := range allFamilies(env) {
		if c.Name() == name {
			f = c
			break
		}
	}
	if f == nil {
		return Draw{}, nil, fmt.Errorf("no shelf called %s", name)
	}
	return fromFamily(ctx, env, f, tries)
}

func fromFamily(ctx context.Context, env Env, f Family, tries int) (Draw, *doc.Document, error) {
	name := f.Name()
	if env.Load == nil {
		return Draw{}, nil, errors.New("no way to open pages")
	}
	var errs []string
	for range max(tries, 1) {
		d, err := drawUnseen(ctx, env, f)
		if err == nil {
			var page *doc.Document
			if page, err = env.Load(ctx, d.Target); err == nil {
				if v := Judge(page, name); !v.OK() {
					err = fmt.Errorf("not reading matter (%s)", strings.Join(v.Reasons, ", "))
				}
			}
			if err == nil {
				d.Family = name
				return d, page, nil
			}
		}
		errs = append(errs, err.Error())
		if ctx.Err() != nil {
			break
		}
	}
	return Draw{}, nil, fmt.Errorf("%s: %s", name, strings.Join(errs, "; "))
}
