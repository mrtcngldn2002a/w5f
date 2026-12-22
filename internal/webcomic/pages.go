package webcomic

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	_ "golang.org/x/image/webp"

	"w5f/internal/fetch"
)

// Pages are a comic's pages for the viewer, read from the site as they are
// turned to.
type Pages struct {
	Comic *Comic
	F     *fetch.Fetcher
	N     int // the newest page
}

func (p *Pages) Len() int          { return p.N }
func (p *Pages) Name(i int) string { return p.Comic.Name }
func (p *Pages) Close() error      { return nil }

func (p *Pages) Open(i int) (io.ReadCloser, error) {
	if i < 0 || i >= p.N {
		return nil, errors.New("no such page")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pg, err := p.Comic.Page(ctx, p.F, i+1)
	if err != nil {
		return nil, err
	}
	var parts [][]byte
	for _, src := range pg.Images {
		b, _, err := body(ctx, p.F, src)
		if err != nil {
			return nil, err
		}
		parts = append(parts, b)
	}
	b, err := sheet(parts, pg.Said)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

// sheetMax is the most pixels a sheet put together here has; a larger one
// (a poster) is shown without what is said under it.
const sheetMax = 12_000_000

// sheet puts a comic's pictures under each other, and under them what the
// artist hid under the pointer, which a viewer has no pointer for. A single
// picture with nothing said stays as it came.
func sheet(parts [][]byte, said string) ([]byte, error) {
	if len(parts) == 0 {
		return nil, errNoPicture
	}
	if len(parts) == 1 && said == "" {
		return parts[0], nil
	}
	w, h := 0, 0
	for _, b := range parts {
		c, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		w, h = max(w, c.Width), h+c.Height
	}
	if len(parts) == 1 && w*h > sheetMax {
		return parts[0], nil
	}
	const margin = 14
	face, err := captionFace(w)
	if err != nil {
		return nil, err
	}
	defer face.Close()
	lineH := face.Metrics().Height.Ceil() + 2
	var lines []string
	if said != "" {
		lines = wrap(face, said, w-2*margin)
	}
	under := 0
	if len(lines) > 0 {
		under = len(lines)*lineH + 2*margin
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h+under))
	draw.Draw(out, out.Bounds(), image.White, image.Point{}, draw.Src)
	y := 0
	for _, b := range parts {
		im, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		s := im.Bounds()
		x := (w - s.Dx()) / 2
		draw.Draw(out, image.Rect(x, y, x+s.Dx(), y+s.Dy()), im, s.Min, draw.Over)
		y += s.Dy()
	}
	d := font.Drawer{Dst: out, Src: image.NewUniform(color.Gray{60}), Face: face}
	for i, l := range lines {
		d.Dot = fixed.P(margin, y+margin+i*lineH+face.Metrics().Ascent.Ceil())
		d.DrawString(l)
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// captionFace is a letter in proportion to the picture's width.
func captionFace(w int) (font.Face, error) {
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{Size: float64(min(max(w/45, 14), 40)), DPI: 72, Hinting: font.HintingFull})
}

func wrap(face font.Face, s string, width int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		next := strings.TrimSpace(line + " " + word)
		if line != "" && font.MeasureString(face, next).Ceil() > width {
			lines = append(lines, line)
			next = word
		}
		line = next
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
