package main

import (
	"bytes"
	_ "embed"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The screen is drawn at 480x270 and scaled up whole, pixels crisp.
const (
	ScreenW = 480
	ScreenH = 270
)

//go:embed assets/fonts/pressstart2p.ttf
var fontData []byte

var fontSource *text.GoTextFaceSource

func init() {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(fontData))
	if err != nil {
		panic(err)
	}
	fontSource = s
}

func face(size float64) *text.GoTextFace { return &text.GoTextFace{Source: fontSource, Size: size} }

// Align is where a line of text sits about its x.
type Align int

const (
	AlignLeft Align = iota
	AlignCenter
	AlignRight
)

// drawText draws a line at (x, y), y its top, in a pixel font of size 8 or 16.
func drawText(dst *ebiten.Image, s string, x, y float64, size float64, c color.Color, a Align) {
	f := face(size)
	op := &text.DrawOptions{}
	switch a {
	case AlignCenter:
		op.PrimaryAlign = text.AlignCenter
	case AlignRight:
		op.PrimaryAlign = text.AlignEnd
	}
	op.GeoM.Translate(math.Round(x), math.Round(y))
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, op)
}

// drawTextShadow is drawText with a dark copy a pixel down-right, to read
// over a busy sky.
func drawTextShadow(dst *ebiten.Image, s string, x, y float64, size float64, c color.Color, a Align) {
	drawText(dst, s, x+1, y+1, size, rgba(0x0a0a1aff), a)
	drawText(dst, s, x, y, size, c, a)
}

func textWidth(s string, size float64) float64 { return text.Advance(s, face(size)) }

// rgba is a colour from 0xRRGGBBAA, premultiplied, as Ebitengine wants.
func rgba(v uint32) color.RGBA {
	a := uint32(v & 0xff)
	pm := func(c uint32) uint8 { return uint8((c&0xff)*a/255 + 0) }
	return color.RGBA{pm(v >> 24), pm(v >> 16), pm(v >> 8), uint8(a)}
}

// mix is a to b by t.
func mix(a, b color.RGBA, t float64) color.RGBA {
	t = clamp(t, 0, 1)
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

// alpha is c at opacity a (premultiplied, as Ebitengine wants).
func alpha(c color.RGBA, a float64) color.RGBA {
	a = clamp(a, 0, 1)
	return color.RGBA{uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), uint8(float64(c.A) * a)}
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func rect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.FillRect(dst, float32(math.Round(x)), float32(math.Round(y)), float32(math.Round(w)), float32(math.Round(h)), c, false)
}

func circle(dst *ebiten.Image, x, y, r float64, c color.Color) {
	vector.FillCircle(dst, float32(x), float32(y), float32(r), c, false)
}

func line(dst *ebiten.Image, x0, y0, x1, y1, w float64, c color.Color) {
	vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(w), c, false)
}

var scratchPath vector.Path

// poly fills the polygon through pts, flat pairs x0, y0, x1, y1, ...
func poly(dst *ebiten.Image, c color.Color, pts ...float64) {
	polyBlend(dst, c, ebiten.BlendSourceOver, pts...)
}

// glow adds light: the polygon brightens what's under it.
func glow(dst *ebiten.Image, c color.Color, pts ...float64) {
	polyBlend(dst, c, ebiten.BlendLighter, pts...)
}

func polyBlend(dst *ebiten.Image, c color.Color, blend ebiten.Blend, pts ...float64) {
	p := &scratchPath
	p.Reset()
	for i := 0; i+1 < len(pts); i += 2 {
		if i == 0 {
			p.MoveTo(float32(pts[i]), float32(pts[i+1]))
		} else {
			p.LineTo(float32(pts[i]), float32(pts[i+1]))
		}
	}
	p.Close()
	op := &vector.DrawPathOptions{Blend: blend}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, p, nil, op)
}

// glowRect adds a box of light.
func glowRect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	glow(dst, c, x, y, x+w, y, x+w, y+h, x, y+h)
}

// ellipse fills an ellipse, or the top half of one when half.
func ellipse(dst *ebiten.Image, cx, cy, rx, ry float64, c color.Color, half bool) {
	n := 24
	pts := make([]float64, 0, 2*(n+1))
	a0, a1 := 0.0, 2*math.Pi
	if half {
		a0, a1 = math.Pi, 2*math.Pi
	}
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		pts = append(pts, cx+rx*math.Cos(a), cy+ry*math.Sin(a))
	}
	poly(dst, c, pts...)
}

// gradient fills a box top to bottom from a to b, in bands.
func gradient(dst *ebiten.Image, x, y, w, h float64, a, b color.RGBA) {
	for i := 0.0; i < h; i += 2 {
		rect(dst, x, y+i, w, 2, mix(a, b, i/h))
	}
}

// panel is a box for text: dark, a light rim.
func panel(dst *ebiten.Image, x, y, w, h float64) {
	rect(dst, x, y, w, h, rgba(0x0b1030e8))
	vector.StrokeRect(dst, float32(x)+0.5, float32(y)+0.5, float32(w)-1, float32(h)-1, 1, rgba(0xd8c38aff), false)
}
