package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/png"
	"strconv"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed assets/claude.png assets/openai.png
var logos embed.FS

// barApps are the apps shown in the menu bar, each with its logo.
var barApps = []struct{ app, logo string }{
	{"Claude", "assets/claude.png"},
	{"Codex", "assets/openai.png"},
}

const (
	barHeight = 44 // drawn at 2x; macOS scales the image to the height of the menu bar
	logoSize  = 36
	fontSize  = 28
	gapInner  = 8
	gapOuter  = 28
	padding   = 4
)

// planLabel is the fullest window of a plan as "30%", or "–" when the usage is unknown.
func planLabel(ls []Limit) string {
	if len(ls) == 0 {
		return "–"
	}
	top := ls[0].Pct
	for _, l := range ls {
		top = max(top, l.Pct)
	}
	return fmtPct(top)
}

func fmtPct(p float64) string { return strconv.Itoa(int(p+0.5)) + "%" }

// renderBar draws "logo 30%  logo 6%" as a black PNG with alpha, for use as a template image.
func renderBar(u Usage) ([]byte, error) {
	ttf, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(ttf, &opentype.FaceOptions{Size: fontSize, DPI: 72})
	if err != nil {
		return nil, err
	}
	defer face.Close()

	type item struct {
		logo  image.Image
		label string
		w     int
	}
	var items []item
	width := 2 * padding
	for i, a := range barApps {
		raw, err := logos.ReadFile(a.logo)
		if err != nil {
			return nil, err
		}
		src, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		small := image.NewNRGBA(image.Rect(0, 0, logoSize, logoSize))
		draw.CatmullRom.Scale(small, small.Bounds(), src, src.Bounds(), draw.Over, nil)
		label := planLabel(u.For(a.app))
		w := logoSize + gapInner + font.MeasureString(face, label).Ceil()
		items = append(items, item{small, label, w})
		width += w
		if i < len(barApps)-1 {
			width += gapOuter
		}
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, barHeight))
	m := face.Metrics()
	baseline := (barHeight + m.Ascent.Round() - m.Descent.Round()) / 2
	x := padding
	for _, it := range items {
		draw.Draw(img, image.Rect(x, (barHeight-logoSize)/2, x+logoSize, (barHeight+logoSize)/2), it.logo, image.Point{}, draw.Over)
		d := font.Drawer{Dst: img, Src: image.NewUniform(color.Black), Face: face,
			Dot: fixed.P(x+logoSize+gapInner, baseline)}
		d.DrawString(it.label)
		x += it.w + gapOuter
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
