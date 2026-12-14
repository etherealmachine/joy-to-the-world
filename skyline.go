package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Roof is the shape of a city's rooftops.
type Roof int

const (
	Gable   Roof = iota // a pitched roof, peak in the middle
	Mansard             // Paris's: steep sides, dormers, flat top
	Flat                // a parapet, and what stands on it
	Curved              // East Asia's tiles, eaves turned up
	Hip                 // a low tiled roof
)

// Monument is a landmark on the skyline, X along the layer behind.
type Monument struct {
	X    float64
	Draw func(p *Painter) // drawn once, into its sprite
	Live func(p *Painter) // drawn over it every frame: what blinks or turns
}

// Style is how a city looks: its sky, its far hills, its landmarks, its
// skyline and its rooftops.
type Style struct {
	SkyTop, SkyBot color.RGBA
	StarLine       float64 // stars above this height
	Moon, Aurora   bool
	Far            func(dst *ebiten.Image, off float64, st *Style)
	Monuments      []Monument
	Sil, Light     color.RGBA // the landmarks' silhouette and their lights
	Mid, MidLit    color.RGBA // the skyline behind
	Facades        []color.RGBA
	Roof           Roof
	RoofCol        color.RGBA
	Chimneys       bool // presents down chimneys; else in at a window
	Snow           bool
	Lights         bool // Christmas lights on the eaves
	Palms          bool
	Fog            bool
	Window         color.RGBA
	Wall, RoofMat  Material  // what the houses are built of
	Specials       []Special // the city's own buildings, among its houses
}

// Painter draws a landmark about its foot: dx across from its middle, h
// up from the ground.
type Painter struct {
	dst     *ebiten.Image
	x, base float64
	s, l    color.RGBA
	t       float64
}

func (p *Painter) RC(c color.RGBA, dx, h, w, hh float64) {
	rect(p.dst, p.x+dx, p.base-h-hh, w, hh, c)
}
func (p *Painter) R(dx, h, w, hh float64) { p.RC(p.s, dx, h, w, hh) }

func (p *Painter) PC(c color.RGBA, pts ...float64) {
	q := make([]float64, len(pts))
	for i := 0; i+1 < len(pts); i += 2 {
		q[i], q[i+1] = p.x+pts[i], p.base-pts[i+1]
	}
	poly(p.dst, c, q...)
}
func (p *Painter) P(pts ...float64) { p.PC(p.s, pts...) }

func (p *Painter) CC(c color.RGBA, dx, h, r float64) { circle(p.dst, p.x+dx, p.base-h, r, c) }

// EC is an ellipse about (dx, h), or its top half, a dome, when half.
func (p *Painter) EC(c color.RGBA, dx, h, rx, ry float64, half bool) {
	ellipse(p.dst, p.x+dx, p.base-h, rx, ry, c, half)
}

func (p *Painter) LC(c color.RGBA, dx0, h0, dx1, h1, w float64) {
	line(p.dst, p.x+dx0, p.base-h0, p.x+dx1, p.base-h1, w, c)
}

// Win scatters lit windows over a box, from a seed.
func (p *Painter) Win(dx, h, w, hh float64, seed uint32, c color.RGBA) {
	s := seed
	for y := h + 3; y < h+hh-3; y += 5 {
		for x := dx + 2; x < dx+w-2; x += 4 {
			s = s*1664525 + 1013904223
			if s>>24 < 90 {
				p.RC(c, x, y, 2, 2)
			}
		}
	}
}

// twinkle is on and off, a few times a second, out of step by k.
func (p *Painter) twinkle(k float64) bool { return math.Sin(p.t*5+k*7.3) > 0.3 }

// farHills draws a range of hills from heights across the screen and a bit.
func farHills(dst *ebiten.Image, off float64, c color.RGBA, base float64, hs ...float64) {
	n := len(hs)
	pts := []float64{-off, ScreenH}
	span := (ScreenW + 160) / float64(n-1)
	for i, h := range hs {
		pts = append(pts, -off+float64(i)*span, base-h)
	}
	pts = append(pts, -off+float64(n-1)*span, ScreenH)
	poly(dst, c, pts...)
}

// farColor is far hills at night: darker than the sky behind their tops,
// a little of the sky's colour in them.
func farColor(st *Style) color.RGBA {
	return mix(mix(st.SkyTop, st.SkyBot, 0.45), rgba(0x000000ff), 0.3)
}

// snowCap whitens a peak's top.
func snowCap(dst *ebiten.Image, x, top, w, h float64) {
	poly(dst, rgba(0xdfe6f2ff), x, top, x+w/2, top+h, x+w/4, top+h*0.8, x, top+h*1.1, x-w/4, top+h*0.8, x-w/2, top+h)
}

func roofRise(st *Style, h *House, x float64) float64 {
	mid := h.X + h.W/2
	d := math.Abs(x-mid) / (h.W / 2)
	switch st.Roof {
	case Gable:
		return math.Min(h.W*0.32, 20) * (1 - d)
	case Mansard:
		return 12
	case Curved:
		return 12 * (1 - math.Pow(d, 1.6))
	case Hip:
		return 9 * (1 - d)
	}
	return 3
}

// drawHouse draws a house of the city at screen x.
func drawHouse(dst *ebiten.Image, st *Style, h *House, x, t float64) {
	top, w := h.Top, h.W
	shade := mix(h.Color, rgba(0x000000ff), 0.45)
	rect(dst, x, top, w, ScreenH-top, shade)
	roof := mix(st.RoofCol, rgba(0x000000ff), 0.25)
	snow := rgba(0xe8eef8ff)
	switch st.Roof {
	case Gable:
		r := math.Min(w*0.32, 20)
		poly(dst, roof, x-2, top, x+w/2, top-r, x+w+2, top)
		if st.Snow {
			poly(dst, snow, x-2, top, x+w/2, top-r, x+w+2, top, x+w/2, top-r+3)
		}
	case Mansard:
		poly(dst, roof, x-1, top, x+4, top-12, x+w-4, top-12, x+w+1, top)
		for dx := x + 8; dx < x+w-10; dx += 14 {
			rect(dst, dx, top-10, 6, 7, mix(h.Color, rgba(0x000000ff), 0.3))
			rect(dst, dx+1, top-8, 4, 5, dimOrLit(h.Seed+uint32(dx), st))
		}
	case Flat:
		rect(dst, x-1, top-3, w+2, 3, roof)
		switch h.Kind {
		case 0: // a water tank
			rect(dst, x+w*0.6, top-14, 10, 9, mix(roof, rgba(0x6b4a2aff), 0.6))
			rect(dst, x+w*0.6+1, top-5, 1, 2, roof)
			rect(dst, x+w*0.6+8, top-5, 1, 2, roof)
			poly(dst, roof, x+w*0.6-1, top-14, x+w*0.6+5, top-19, x+w*0.6+11, top-14)
		case 1: // a dish
			ellipse(dst, x+w*0.3, top-6, 5, 3, roof, false)
			rect(dst, x+w*0.3, top-6, 1, 3, roof)
		case 2: // a little dome
			ellipse(dst, x+w*0.7, top-3, 6, 6, mix(h.Color, rgba(0xffffffff), 0.1), true)
		}
		if st.Snow {
			rect(dst, x-1, top-4, w+2, 2, snow)
		}
	case Curved:
		poly(dst, roof, x-5, top-5, x+2, top-2, x+8, top-12, x+w-8, top-12, x+w-2, top-2, x+w+5, top-5, x+w+2, top, x-2, top)
		if st.Snow {
			rect(dst, x+8, top-13, w-16, 2, snow)
		}
	case Hip:
		poly(dst, roof, x-3, top, x+w*0.25, top-9, x+w*0.75, top-9, x+w+3, top)
	}
	// Windows: a grid, some lit.
	s := h.Seed
	for wy := top + 8; wy < ScreenH-4; wy += 14 {
		for wx := x + 6; wx < x+w-10; wx += 13 {
			s = s*1664525 + 1013904223
			c := dimOrLit(s, st)
			rect(dst, wx, wy, 6, 8, c)
			rect(dst, wx, wy+3, 6, 1, shade)
		}
	}
	if st.Palms && h.Kind == 3 {
		drawPalm(dst, x+w-2, top+30, h.Seed)
	}
	if h.Target == Nice {
		if st.Chimneys {
			cy := h.TY
			ch := top - roofRise(st, h, h.TX) - cy + 2
			col := mix(h.Color, rgba(0x000000ff), 0.3)
			rect(dst, h.TX-5-(h.X-x), cy, 10, ch, col)
			rect(dst, h.TX-6-(h.X-x), cy-2, 12, 3, mix(col, rgba(0x000000ff), 0.2))
			if st.Snow {
				rect(dst, h.TX-6-(h.X-x), cy-3, 12, 2, snow)
			}
		} else {
			// An open window, warm, a wreath on it.
			wx := h.TX - (h.X - x)
			rect(dst, wx-6, h.TY-7, 12, 14, rgba(0xffd98aff))
			rect(dst, wx-1, h.TY-7, 1, 14, shade)
			vector.StrokeCircle(dst, float32(wx), float32(h.TY-10), 3, 1.5, rgba(0x2e8b3aff), false)
		}
	}
}

// drawLights strings Christmas lights along a house's eave, chasing.
func drawLights(dst *ebiten.Image, st *Style, h *House, x, t float64) {
	top, w := h.Top, h.W
	for dx := 2.0; dx < w-1; dx += 4 {
		ly := top + 1
		if st.Roof == Gable {
			ly = top - 1
		}
		k := int(dx/4+t*3) % 4
		c := []uint32{0xff4040ff, 0x40ff60ff, 0xffd040ff, 0x40a0ffff}[k]
		rect(dst, x+dx, ly, 1, 1, rgba(c))
		rect(dst, x+dx-1, ly-1, 3, 3, alpha(rgba(c), 0.18))
	}
}

func dimOrLit(s uint32, st *Style) color.RGBA {
	s = s*2654435761 + 12345
	if s>>24 < 70 {
		return st.Window
	}
	return rgba(0x1a2038ff)
}

func drawPalm(dst *ebiten.Image, x, y float64, seed uint32) {
	trunk := rgba(0x1d2a22ff)
	for k := 0.0; k < 34; k += 2 {
		rect(dst, x+math.Sin(k/14)*5, y-k, 2, 2, trunk)
	}
	tx, ty := x+math.Sin(34.0/14)*5, y-34
	for _, a := range []float64{-2.8, -2.2, -1.6, -0.9, -0.3} {
		ex, ey := tx+math.Cos(a)*12, ty+math.Sin(a)*6+6
		line(dst, tx, ty, ex, ey, 2, rgba(0x1f3d2aff))
	}
}

// onion is a Russian dome on a drum.
func onion(p *Painter, dx, h, r float64, c color.RGBA) {
	p.R(dx-r*0.7, 0, r*1.4, h)
	p.EC(c, dx, h+r, r, r*1.1, false)
	p.PC(c, dx-r*0.5, h+r*1.6, dx+r*0.5, h+r*1.6, dx, h+r*2.8)
	p.RC(rgba(0xf5d76eff), dx-0.5, h+r*2.8, 1, 4)
}

// tower is a skyscraper with lit windows.
func tower(p *Painter, dx, w, h float64, seed uint32) {
	p.R(dx, 0, w, h)
	p.Win(dx, 0, w, h, seed, p.l)
}

var styles map[string]*Style

func styleFor(name string) *Style {
	if s, ok := styles[name]; ok {
		return s
	}
	return styles["London"]
}

func init() {
	night := func(top, bot uint32) (color.RGBA, color.RGBA) { return rgba(top), rgba(bot) }
	warm := rgba(0xffd98aff)
	styles = map[string]*Style{}

	// Oceania.
	t, b := night(0x0a1a3aff, 0x2a4a7aff)
	styles["Auckland"] = &Style{SkyTop: t, SkyBot: b, StarLine: 160, Moon: true,
		Far: func(d *ebiten.Image, off float64, st *Style) {
			// Rangitoto, the even cone over the harbour.
			poly(d, farColor(st), 60-off, 200, 150-off, 160, 190-off, 156, 280-off, 200)
		},
		Monuments: []Monument{{330, func(p *Painter) { // Sky Tower
			p.R(-3, 0, 6, 120)
			p.R(-9, 100, 18, 12)
			p.RC(p.l, -8, 104, 16, 2)
			p.R(-5, 112, 10, 4)
			p.R(-1, 116, 2, 34)
			if p.twinkle(1) {
				p.RC(rgba(0xff4040ff), -1, 150, 2, 2)
			}
		}, nil}, {640, func(p *Painter) { // the Harbour Bridge
			p.R(-90, 20, 180, 3)
			for i := -80.0; i <= 80; i += 8 {
				hgt := 20 + 18*(1-math.Abs(i)/80)
				p.R(i, 20, 2, hgt-20+2)
			}
			p.LC(p.s, -80, 22, 0, 40, 2)
			p.LC(p.s, 0, 40, 80, 22, 2)
		}, nil}},
		Sil: rgba(0x0d1426ff), Light: warm, Mid: rgba(0x18264aff), MidLit: rgba(0xffcf6a90),
		Facades: []color.RGBA{rgba(0xe8e4dcff), rgba(0xd8d0c0ff), rgba(0xc8d4dcff)}, Roof: Gable, RoofCol: rgba(0xa83a3aff),
		Chimneys: true, Lights: true, Window: warm}

	t, b = night(0x081638ff, 0x2a3f78ff)
	styles["Sydney"] = &Style{SkyTop: t, SkyBot: b, StarLine: 170, Moon: true,
		Monuments: []Monument{{300, func(p *Painter) { // the Opera House
			p.R(-60, 0, 120, 10)
			sail := rgba(0xeae4cfff)
			shade := rgba(0xb8b29dff)
			for _, s := range [][3]float64{{-56, 34, 50}, {-34, 44, 72}, {-6, 34, 58}, {20, 40, 80}, {48, 30, 54}} {
				p.PC(shade, s[0], 10, s[0]+s[1]*0.3, s[2]+10, s[0]+s[1], 10)
				p.PC(sail, s[0]+s[1]*0.15, 10, s[0]+s[1]*0.3, s[2]+10, s[0]+s[1], 10)
			}
		}, nil}, {700, func(p *Painter) { // the Harbour Bridge
			p.R(-110, 0, 16, 46)
			p.R(94, 0, 16, 46)
			p.R(-110, 26, 220, 3)
			prev := [2]float64{-94, 26}
			for i := -94.0; i <= 94; i += 6 {
				a := 26 + 52*(1-(i/94)*(i/94))
				p.LC(p.s, prev[0], prev[1], i, a, 3)
				p.R(i, 26, 1, a-26)
				prev = [2]float64{i, a}
			}
			for i := -90.0; i <= 90; i += 10 {
				if p.twinkle(i) {
					p.RC(p.l, i, 27+52*(1-(i/94)*(i/94)), 1, 1)
				}
			}
		}, nil}, {950, func(p *Painter) { // Sydney Tower
			p.R(-2, 0, 4, 110)
			p.EC(p.s, 0, 110, 10, 8, false)
			p.RC(p.l, -8, 109, 16, 2)
			p.R(-1, 118, 2, 24)
		}, nil}},
		Sil: rgba(0x0c1428ff), Light: warm, Mid: rgba(0x172a50ff), MidLit: rgba(0xffcf6a90),
		Facades: []color.RGBA{rgba(0xa8603aff), rgba(0xc88a5aff), rgba(0xe0d0b0ff)}, Roof: Hip, RoofCol: rgba(0xb0502aff),
		Chimneys: true, Palms: true, Window: warm}

	// East Asia.
	t, b = night(0x0b0a2eff, 0x3a2a6aff)
	styles["Tokyo"] = &Style{SkyTop: t, SkyBot: b, StarLine: 110,
		Far: func(d *ebiten.Image, off float64, st *Style) { // Fuji
			poly(d, farColor(st), 80-off, 206, 190-off, 104, 214-off, 100, 330-off, 206)
			snowCap(d, 202-off, 100, 50, 26)
		},
		Monuments: []Monument{{360, func(p *Painter) { // Tokyo Tower
			red, white := rgba(0xf0582aff), rgba(0xf4e8d8ff)
			p.PC(red, -18, 0, 18, 0, 4, 100, -4, 100)
			p.PC(p.s, -10, 0, 10, 0, 0, 40)
			p.RC(white, -12, 58, 24, 6)
			p.RC(white, -5, 92, 10, 4)
			p.RC(red, -1, 100, 2, 34)
			for h := 10.0; h < 100; h += 10 {
				hw := 18 - h*0.14
				p.LC(white, -hw, h, hw, h, 1)
			}
		}, nil}, {700, func(p *Painter) { // Skytree
			p.P(-9, 0, 9, 0, 3, 150, -3, 150)
			p.RC(rgba(0x8ab8ffff), -6, 108, 12, 6)
			p.RC(rgba(0x8ab8ffff), -4, 134, 8, 3)
			p.R(-1, 150, 2, 22)
			for h := 6.0; h < 150; h += 12 {
				p.RC(rgba(0x6a8ae0ff), -0.5, h, 1, 4)
			}
		}, nil}},
		Sil: rgba(0x0d0b22ff), Light: rgba(0xffd0a0ff), Mid: rgba(0x221a46ff), MidLit: rgba(0xff9ad590),
		Facades: []color.RGBA{rgba(0xd8d4ccff), rgba(0xb8b0a4ff), rgba(0xc8c0b8ff)}, Roof: Curved, RoofCol: rgba(0x3e4654ff),
		Lights: true, Window: rgba(0xfff0c8ff)}

	t, b = night(0x0a1630ff, 0x2c3e60ff)
	styles["Seoul"] = &Style{SkyTop: t, SkyBot: b, StarLine: 150,
		Far: func(d *ebiten.Image, off float64, st *Style) {
			farHills(d, off, farColor(st), 206, 40, 80, 60, 96, 70, 50, 84, 40)
		},
		Monuments: []Monument{{320, func(p *Painter) { // N Seoul Tower on Namsan
			p.EC(farColor(styles["Seoul"]), 0, 0, 80, 46, true)
			tw := rgba(0xd8dce8ff)
			p.RC(tw, -3, 40, 6, 52)
			p.RC(tw, -9, 88, 18, 9)
			p.RC(rgba(0x7ad0ffff), -8, 91, 16, 2)
			p.RC(tw, -1, 97, 2, 30)
			if p.twinkle(4) {
				p.RC(rgba(0xff4040ff), -1, 127, 2, 2)
			}
		}, nil}, {720, func(p *Painter) { // Lotte World Tower
			p.P(-12, 0, 12, 0, 2, 150, -2, 150)
			p.RC(p.l, -1, 10, 2, 136)
			p.Win(-10, 0, 20, 100, 7, p.l)
		}, nil}},
		Sil: rgba(0x0c1426ff), Light: rgba(0xfff0c8ff), Mid: rgba(0x1a2a48ff), MidLit: rgba(0xffe0a090),
		Facades: []color.RGBA{rgba(0xd8d8d0ff), rgba(0xb0a898ff)}, Roof: Curved, RoofCol: rgba(0x2a2e38ff),
		Snow: true, Lights: true, Window: warm}

	t, b = night(0x0c1028ff, 0x3a3050ff)
	styles["Beijing"] = &Style{SkyTop: t, SkyBot: b, StarLine: 120,
		Far: func(d *ebiten.Image, off float64, st *Style) {
			farHills(d, off, farColor(st), 206, 30, 54, 40, 60, 36, 50, 30)
		},
		Monuments: []Monument{{300, func(p *Painter) { // the Temple of Heaven
			blue, red, gold := rgba(0x2b4a9aff), rgba(0xa8302aff), rgba(0xf5d76eff)
			p.RC(rgba(0xd8d4c8ff), -36, 0, 72, 5)
			p.RC(rgba(0xc8c4b8ff), -28, 5, 56, 5)
			p.RC(red, -16, 10, 32, 12)
			p.PC(blue, -26, 22, 26, 22, 18, 31, -18, 31)
			p.RC(red, -12, 31, 24, 8)
			p.PC(blue, -20, 39, 20, 39, 13, 47, -13, 47)
			p.RC(red, -8, 47, 16, 7)
			p.PC(blue, -14, 54, 14, 54, 0, 68)
			p.CC(gold, 0, 70, 2)
		}, nil}, {640, func(p *Painter) { // the Gate of Heavenly Peace
			red := rgba(0x9a2a24ff)
			p.RC(red, -60, 0, 120, 26)
			p.RC(p.s, -8, 0, 16, 14)
			p.PC(rgba(0xc89a3aff), -70, 26, 70, 26, 74, 30, 58, 36, -58, 36, -74, 30)
			p.RC(red, -46, 36, 92, 10)
			p.PC(rgba(0xc89a3aff), -56, 46, 56, 46, 60, 50, 40, 58, -40, 58, -60, 50)
		}, nil}, {920, func(p *Painter) { // CCTV's loop
			p.P(-30, 0, -16, 0, -12, 110, -26, 110)
			p.P(14, 0, 28, 0, 24, 90, 10, 90)
			p.P(-26, 110, 24, 90, 24, 72, -12, 92)
			p.Win(-26, 10, 12, 90, 3, p.l)
		}, nil}},
		Sil: rgba(0x0e0c1eff), Light: warm, Mid: rgba(0x241e3aff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0x8a8a8aff), rgba(0x9a9488ff), rgba(0x7a7c80ff)}, Roof: Curved, RoofCol: rgba(0x3a3c42ff),
		Lights: true, Window: rgba(0xffb070ff)}

	t, b = night(0x0a0a28ff, 0x40205aff)
	styles["Hong Kong"] = &Style{SkyTop: t, SkyBot: b, StarLine: 80,
		Far: func(d *ebiten.Image, off float64, st *Style) { // Victoria Peak
			farHills(d, off, farColor(st), 206, 60, 110, 96, 120, 80, 70, 100, 60)
		},
		Monuments: []Monument{{280, func(p *Painter) { // Bank of China Tower
			p.P(-14, 0, 14, 0, 14, 96, 2, 132, -14, 110)
			p.LC(rgba(0xe8f0ffff), -14, 0, 14, 40, 1)
			p.LC(rgba(0xe8f0ffff), 14, 0, -14, 40, 1)
			p.LC(rgba(0xe8f0ffff), -14, 40, 14, 80, 1)
			p.LC(rgba(0xe8f0ffff), 14, 40, -14, 80, 1)
			p.R(-1, 120, 1, 26)
			p.R(4, 116, 1, 24)
		}, nil}, {500, func(p *Painter) { // a cluster of towers, in neon
			for i, d := range [][3]float64{{-60, 14, 90}, {-44, 18, 120}, {-24, 12, 76}, {-10, 20, 104}, {12, 16, 130}, {30, 14, 84}, {46, 18, 110}} {
				tower(p, d[0], d[1], d[2], uint32(i*31+5))
				c := []uint32{0xff4fa0ff, 0x4fd0ffff, 0xb070ffff}[i%3]
				p.RC(rgba(c), d[0], d[2]-6, d[1], 2)
			}
		}, nil}, {800, func(p *Painter) { // IFC
			p.R(-12, 0, 24, 140)
			p.P(-12, 140, 12, 140, 7, 162, -7, 162)
			p.Win(-12, 0, 24, 140, 11, p.l)
		}, nil}},
		Sil: rgba(0x0c0a20ff), Light: rgba(0xd0e4ffff), Mid: rgba(0x221840ff), MidLit: rgba(0xffa0e090),
		Facades: []color.RGBA{rgba(0xc8d8d0ff), rgba(0xe0d0b8ff), rgba(0xb8c0d0ff)}, Roof: Flat, RoofCol: rgba(0x4a4a58ff),
		Lights: true, Window: rgba(0xe8f0ffff)}

	t, b = night(0x0c1230ff, 0x3a3a6aff)
	styles["Bangkok"] = &Style{SkyTop: t, SkyBot: b, StarLine: 130, Moon: true,
		Monuments: []Monument{{340, func(p *Painter) { // Wat Arun
			c := rgba(0xd8c8a8ff)
			p.PC(c, -24, 0, 24, 0, 12, 60, 7, 92, 2, 124, -2, 124, -7, 92, -12, 60)
			for _, h := range []float64{20, 40, 60, 80, 100} {
				hw := 24 - h*0.18
				p.RC(rgba(0xf5d76eff), -hw, h, 2*hw, 2)
			}
			for _, dx := range []float64{-52, 52} {
				p.PC(c, dx-10, 0, dx+10, 0, dx+2, 54, dx-2, 54)
				p.RC(rgba(0xf5d76eff), dx-6, 24, 12, 2)
			}
		}, nil}, {700, func(p *Painter) { // the Grand Palace's roofs
			gold, green, orange := rgba(0xf5c040ff), rgba(0x2e7a4aff), rgba(0xd0582aff)
			p.RC(rgba(0xe8e0d0ff), -60, 0, 120, 26)
			p.PC(orange, -64, 26, 64, 26, 0, 58)
			p.PC(green, -46, 26, 46, 26, 0, 50)
			p.PC(orange, -30, 40, 30, 40, 0, 64)
			p.PC(gold, -4, 60, 4, 60, 0, 96)
		}, nil}},
		Sil: rgba(0x0c1028ff), Light: warm, Mid: rgba(0x1c2448ff), MidLit: rgba(0xffd88a90),
		Facades: []color.RGBA{rgba(0xe8e4d8ff), rgba(0x6fb0a8ff), rgba(0xd8c090ff)}, Roof: Curved, RoofCol: rgba(0xc0582aff),
		Palms: true, Lights: true, Window: warm}

	// South Asia and the Gulf.
	t, b = night(0x0c1030ff, 0x4a3460ff)
	styles["Mumbai"] = &Style{SkyTop: t, SkyBot: b, StarLine: 110, Moon: true,
		Monuments: []Monument{{320, func(p *Painter) { // the Gateway of India
			c := rgba(0xc8a878ff)
			p.RC(c, -40, 0, 80, 52)
			p.EC(rgba(0x2a2850ff), 0, 26, 12, 16, false)
			p.RC(rgba(0x2a2850ff), -12, 0, 24, 26)
			for _, dx := range []float64{-40, -16, 6, 30} {
				p.RC(c, dx, 52, 10, 12)
				p.EC(c, dx+5, 64, 5, 5, true)
			}
			p.Win(-38, 30, 20, 20, 3, warm)
		}, nil}, {680, func(p *Painter) { // the Taj hotel
			c := rgba(0xd8c0a0ff)
			p.RC(c, -70, 0, 140, 50)
			p.Win(-70, 0, 140, 50, 9, warm)
			p.EC(rgba(0xb0503aff), 0, 50, 16, 18, true)
			for _, dx := range []float64{-50, -26, 26, 50} {
				p.EC(rgba(0xb0503aff), dx, 50, 7, 9, true)
			}
		}, nil}},
		Sil: rgba(0x0e0c24ff), Light: warm, Mid: rgba(0x201c44ff), MidLit: rgba(0xffc87090),
		Facades: []color.RGBA{rgba(0xe0a050ff), rgba(0x6fa8c0ff), rgba(0xd06a6aff), rgba(0xe8d8b8ff)}, Roof: Flat, RoofCol: rgba(0x5a5048ff),
		Palms: true, Lights: true, Window: rgba(0xffc070ff)}

	t, b = night(0x0e0c30ff, 0x5a3a6aff)
	styles["Dubai"] = &Style{SkyTop: t, SkyBot: b, StarLine: 140, Moon: true,
		Far: func(d *ebiten.Image, off float64, st *Style) { // dunes
			farHills(d, off, farColor(st), 210, 10, 22, 12, 26, 14, 20, 8)
		},
		Monuments: []Monument{{360, func(p *Painter) { // Burj Khalifa
			for i, s := range [][2]float64{{14, 40}, {11, 40}, {8, 36}, {5, 24}, {3, 14}, {1.5, 12}, {0.5, 18}} {
				h := 0.0
				for _, q := range [][2]float64{{14, 40}, {11, 40}, {8, 36}, {5, 24}, {3, 14}, {1.5, 12}, {0.5, 18}}[:i] {
					h += q[1]
				}
				p.R(-s[0], h, 2*s[0], s[1])
				p.RC(rgba(0xc8d8ffff), -0.5, h, 1, s[1])
			}
			if p.twinkle(3) {
				p.RC(rgba(0xff4040ff), -0.5, 184, 1, 2)
			}
		}, nil}, {720, func(p *Painter) { // Burj Al Arab
			p.PC(rgba(0xe8eef8ff), -18, 0, -12, 100, 6, 92, 20, 60, 18, 0)
			p.PC(p.s, -18, 0, -12, 100, -8, 100, -10, 0)
			p.EC(p.s, 14, 74, 8, 2, false)
			p.RC(rgba(0x8a5cffff), -6, 20, 20, 50)
		}, nil}},
		Sil: rgba(0x100c26ff), Light: rgba(0xfff0d8ff), Mid: rgba(0x261c48ff), MidLit: rgba(0xfff0c090),
		Facades: []color.RGBA{rgba(0xe8dcc0ff), rgba(0xf0e8d8ff), rgba(0xd8c8a8ff)}, Roof: Flat, RoofCol: rgba(0xc8b898ff),
		Palms: true, Window: rgba(0xfff0d0ff)}

	// Europe.
	t, b = night(0x0a1028ff, 0x34405cff)
	styles["Moscow"] = &Style{SkyTop: t, SkyBot: b, StarLine: 100,
		Monuments: []Monument{{330, func(p *Painter) { // St Basil's
			brick := rgba(0xa8402aff)
			p.RC(brick, -50, 0, 100, 48)
			p.Win(-50, 4, 100, 40, 12, rgba(0xffe0a0ff))
			p.s = brick
			onion(p, 0, 84, 12, rgba(0xf5c040ff))
			onion(p, -28, 64, 10, rgba(0x2e8a5aff))
			onion(p, 28, 64, 10, rgba(0x3a6ad0ff))
			onion(p, -44, 54, 8, rgba(0xe04a3aff))
			onion(p, 44, 54, 8, rgba(0x40b0a0ff))
		}, nil}, {660, func(p *Painter) { // the Spasskaya Tower
			brick := rgba(0x8a2e24ff)
			p.RC(brick, -80, 0, 160, 22)
			for dx := -80.0; dx < 80; dx += 8 {
				p.RC(brick, dx, 22, 4, 4)
			}
			p.RC(brick, -11, 0, 22, 64)
			p.RC(brick, -8, 64, 16, 22)
			p.CC(rgba(0xf5e8c0ff), 0, 74, 5)
			p.PC(rgba(0x2e6a4aff), -7, 86, 7, 86, 0, 120)
			p.CC(rgba(0xff2a2aff), 0, 123, 3)
		}, nil}},
		Sil: rgba(0x0c1020ff), Light: warm, Mid: rgba(0x1c2640ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xc9a86aff), rgba(0xa3b4c4ff), rgba(0xd8c8b0ff), rgba(0xb88a7aff)}, Roof: Gable, RoofCol: rgba(0x3d5e4aff),
		Chimneys: true, Snow: true, Lights: true, Window: warm}

	t, b = night(0x0e0c2aff, 0x3c3050ff)
	styles["Rome"] = &Style{SkyTop: t, SkyBot: b, StarLine: 130, Moon: true,
		Monuments: []Monument{{340, func(p *Painter) { // the Colosseum
			c := rgba(0xb89a70ff)
			p.PC(c, -70, 0, 70, 0, 70, 50, 40, 64, -70, 64)
			for row := 0.0; row < 3; row++ {
				for dx := -64.0; dx < 64; dx += 10 {
					if row == 2 && dx > 30 {
						continue
					}
					p.RC(rgba(0xffc070ff), dx, 4+row*18, 5, 10)
				}
			}
		}, nil}, {700, func(p *Painter) { // St Peter's
			c := rgba(0x9a9a9aff)
			p.R(-50, 0, 100, 34)
			p.RC(c, -24, 34, 48, 22)
			p.EC(rgba(0x7a8a9aff), 0, 56, 26, 30, true)
			p.R(-3, 84, 6, 10)
			p.R(-1, 94, 2, 8)
			p.R(-4, 98, 8, 2)
			for dx := -44.0; dx < 44; dx += 8 {
				p.RC(rgba(0xffd08aff), dx, 6, 2, 22)
			}
		}, nil}},
		Sil: rgba(0x100c1eff), Light: warm, Mid: rgba(0x241c38ff), MidLit: rgba(0xffc87a90),
		Facades: []color.RGBA{rgba(0xc8803aff), rgba(0xd8a060ff), rgba(0xb86a3aff), rgba(0xe0c090ff)}, Roof: Hip, RoofCol: rgba(0xa0482aff),
		Chimneys: true, Lights: true, Window: warm}

	t, b = night(0x0a0e2aff, 0x2e3a60ff)
	styles["Paris"] = &Style{SkyTop: t, SkyBot: b, StarLine: 120, Moon: true,
		Monuments: []Monument{{320, func(p *Painter) { // the Eiffel Tower, lit gold
			gold := rgba(0xffc861ff)
			p.PC(gold, -34, 0, -22, 0, -8, 44, 8, 44, 22, 0, 34, 0, 12, 52, 5, 100, 2, 142, -2, 142, -5, 100, -12, 52)
			p.EC(p.s, 0, 0, 14, 26, true)
			p.RC(p.s, -16, 44, 32, 3)
			p.RC(p.s, -7, 96, 14, 2)
			p.RC(gold, -1, 142, 2, 8)
		}, func(p *Painter) {
			// It sparkles on the hour, and the beacon turns.
			for k := 0.0; k < 24; k++ {
				if p.twinkle(k) && int(p.t)%8 < 4 {
					hh := 6 + k*5.6
					p.RC(rgba(0xffffffff), (math.Sin(k*3.7))*(26-hh*0.17), hh, 1, 1)
				}
			}
			a := math.Sin(p.t * 0.8)
			p.LC(rgba(0xfff4c060), 0, 150, a*90, 150+30*math.Abs(math.Cos(p.t*0.8)), 3)
		}}, {640, func(p *Painter) { // Sacré-Cœur
			c := rgba(0xe8e4dcff)
			p.EC(p.s, 0, 0, 90, 30, true)
			p.RC(c, -30, 26, 60, 20)
			p.EC(c, 0, 46, 14, 22, true)
			p.RC(c, -2, 68, 4, 8)
			p.EC(c, -22, 46, 7, 10, true)
			p.EC(c, 22, 46, 7, 10, true)
			p.RC(c, 32, 26, 8, 40)
			p.EC(c, 36, 66, 4, 6, true)
		}, nil}, {920, func(p *Painter) { // the Arc de Triomphe
			c := rgba(0xc8bca0ff)
			p.RC(c, -24, 0, 48, 46)
			p.EC(p.s, 0, 22, 8, 10, false)
			p.RC(p.s, -8, 0, 16, 22)
			p.RC(rgba(0xa89c80ff), -24, 40, 48, 2)
		}, nil}},
		Sil: rgba(0x0c1022ff), Light: warm, Mid: rgba(0x1c2444ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xc9b89aff), rgba(0xb8a888ff), rgba(0xd8ccb0ff)}, Roof: Mansard, RoofCol: rgba(0x5a6470ff),
		Chimneys: true, Lights: true, Window: warm}

	t, b = night(0x10141eff, 0x3a4050ff)
	styles["London"] = &Style{SkyTop: t, SkyBot: b, StarLine: 60, Fog: true,
		Monuments: []Monument{{300, func(p *Painter) { // Big Ben and Parliament
			c := rgba(0xa8925aff)
			p.RC(c, -110, 0, 100, 34)
			for dx := -108.0; dx < -12; dx += 12 {
				p.PC(c, dx, 34, dx+4, 34, dx+2, 42)
			}
			p.Win(-110, 2, 100, 30, 21, warm)
			p.RC(c, -10, 0, 20, 92)
			p.CC(rgba(0xfff2c0ff), 0, 80, 7)
			p.LC(p.s, 0, 80, 0, 85, 1)
			p.LC(p.s, 0, 80, 3, 80, 1)
			p.RC(c, -8, 92, 16, 12)
			p.PC(p.s, -9, 104, 9, 104, 0, 136)
		}, nil}, {600, func(p *Painter) { // the London Eye
			cx, cy, r := 0.0, 64.0, 54.0
			for a := 0.0; a < 2*math.Pi; a += math.Pi / 8 {
				p.LC(rgba(0x6a7aa0ff), cx, cy, cx+r*math.Cos(a), cy+r*math.Sin(a), 1)
			}
			vector.StrokeCircle(p.dst, float32(p.x+cx), float32(p.base-cy), float32(r), 2, rgba(0x9ab0e0ff), false)
			p.LC(p.s, -20, 0, 0, 64, 3)
			p.LC(p.s, 20, 0, 0, 64, 3)
		}, func(p *Painter) {
			cx, cy, r := 0.0, 64.0, 54.0
			for a := p.t * 0.05; a < p.t*0.05+2*math.Pi-0.01; a += math.Pi / 8 {
				p.CC(rgba(0xff6ad0ff), cx+r*math.Cos(a), cy+r*math.Sin(a), 2)
			}
		}}, {880, func(p *Painter) { // the Shard
			p.PC(rgba(0x3a4a68ff), -18, 0, 18, 0, 3, 150, -3, 150)
			p.LC(rgba(0x8ab0e8ff), -14, 10, -2, 140, 1)
			p.LC(rgba(0x8ab0e8ff), 12, 10, 2, 140, 1)
		}, nil}},
		Sil: rgba(0x0e1018ff), Light: warm, Mid: rgba(0x232838ff), MidLit: rgba(0xffd08a80),
		Facades: []color.RGBA{rgba(0x7a3b2eff), rgba(0x8c4a32ff), rgba(0x6e4a3aff), rgba(0xd8d0c0ff)}, Roof: Gable, RoofCol: rgba(0x3a3f4aff),
		Chimneys: true, Lights: true, Window: warm}

	t, b = night(0x041420ff, 0x103048ff)
	styles["Reykjavik"] = &Style{SkyTop: t, SkyBot: b, StarLine: 200, Aurora: true,
		Far: func(d *ebiten.Image, off float64, st *Style) { // Esja, snowy
			farHills(d, off, rgba(0x9ab0c8ff), 206, 50, 70, 74, 66, 72, 58, 60)
			farHills(d, off, farColor(st), 210, 20, 30, 26, 34, 22, 28, 20)
		},
		Monuments: []Monument{{360, func(p *Painter) { // Hallgrímskirkja
			c := rgba(0xb8bcc4ff)
			p.PC(c, -36, 0, -36, 18, -28, 18, -28, 32, -20, 32, -20, 48, -12, 48, -12, 70, -5, 70, 0, 116,
				5, 70, 12, 70, 12, 48, 20, 48, 20, 32, 28, 32, 28, 18, 36, 18, 36, 0)
			p.RC(rgba(0xfff0c8ff), -2, 74, 4, 6)
			p.R(-0.5, 116, 1, 6)
		}, nil}, {720, func(p *Painter) { // Harpa, its glass lit
			p.PC(rgba(0x1a2a40ff), -50, 0, 50, 0, 46, 30, 10, 44, -40, 34)
		}, func(p *Painter) {
			for i := 0.0; i < 8; i++ {
				c := []uint32{0x48f0a0a0, 0x60c0ffa0, 0xb080ffa0}[int(i+p.t)%3]
				p.RC(rgba(c), -44+i*11, 4, 8, 22)
			}
		}}},
		Sil: rgba(0x081018ff), Light: warm, Mid: rgba(0x102638ff), MidLit: rgba(0xffe0a090),
		Facades: []color.RGBA{rgba(0xc0392bff), rgba(0xe8e2d0ff), rgba(0x2e86abff), rgba(0xf1c40fff)}, Roof: Gable, RoofCol: rgba(0x5a2a2aff),
		Chimneys: true, Snow: true, Lights: true, Window: warm}

	// Africa.
	t, b = night(0x0a1030ff, 0x403a5aff)
	styles["Nairobi"] = &Style{SkyTop: t, SkyBot: b, StarLine: 170, Moon: true,
		Far: func(d *ebiten.Image, off float64, st *Style) { // Kilimanjaro, far off south
			poly(d, farColor(st), 40-off, 206, 150-off, 132, 230-off, 128, 360-off, 206)
			snowCap(d, 190-off, 128, 90, 14)
		},
		Monuments: []Monument{{340, func(p *Painter) { // the KICC
			p.R(-13, 0, 26, 92)
			p.Win(-13, 0, 26, 92, 5, warm)
			p.PC(rgba(0x8a5a3aff), -18, 92, 18, 92, 12, 98, -12, 98)
			p.R(-1, 98, 2, 12)
			p.R(-40, 0, 30, 24)
			p.EC(p.s, -25, 24, 14, 12, true)
		}, nil}, {700, func(p *Painter) { // acacias
			for _, dx := range []float64{-50, 10, 60} {
				p.R(dx-1, 0, 3, 30)
				p.LC(p.s, dx, 24, dx-10, 34, 2)
				p.LC(p.s, dx, 24, dx+10, 34, 2)
				p.EC(p.s, dx, 36, 22, 6, false)
			}
		}, nil}},
		Sil: rgba(0x0c0e1eff), Light: warm, Mid: rgba(0x1e2240ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xd8a070ff), rgba(0x8ab8a0ff), rgba(0xe0d0b0ff)}, Roof: Gable, RoofCol: rgba(0x8a8f96ff),
		Lights: true, Window: warm}

	t, b = night(0x081030ff, 0x2a3a6aff)
	styles["Cairo"] = &Style{SkyTop: t, SkyBot: b, StarLine: 170, Moon: true,
		Far: func(d *ebiten.Image, off float64, st *Style) { // the pyramids at Giza, in moonlight
			c, s := rgba(0x8a7a64ff), rgba(0x5a4e42ff)
			for _, py := range [][3]float64{{120, 70, 60}, {230, 60, 52}, {310, 34, 30}} {
				poly(d, c, py[0]-py[1]-off, 206, py[0]-off, 206-py[2], py[0]+py[1]-off, 206)
				poly(d, s, py[0]-off, 206-py[2], py[0]+py[1]-off, 206, py[0]+py[1]*0.3-off, 206)
			}
		},
		Monuments: []Monument{{430, func(p *Painter) { // the Citadel's mosque
			c := rgba(0x8a8478ff)
			p.RC(c, -40, 0, 80, 36)
			p.EC(c, 0, 36, 28, 26, true)
			p.EC(c, -24, 36, 10, 10, true)
			p.EC(c, 24, 36, 10, 10, true)
			for _, dx := range []float64{-46, 42} {
				p.RC(c, dx, 0, 4, 104)
				p.PC(c, dx, 104, dx+4, 104, dx+2, 118)
				p.RC(warm, dx, 80, 4, 2)
			}
		}, nil}, {800, func(p *Painter) { // Cairo Tower
			p.R(-5, 0, 10, 104)
			p.PC(p.s, -5, 98, 5, 98, 10, 114, -10, 114)
			p.RC(rgba(0x60c0ffff), -9, 108, 18, 2)
			p.R(-1, 114, 2, 16)
		}, nil}},
		Sil: rgba(0x0e0e1eff), Light: warm, Mid: rgba(0x1c2244ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xc8a878ff), rgba(0xa88a60ff), rgba(0xd8c0a0ff)}, Roof: Flat, RoofCol: rgba(0x8a7a60ff),
		Lights: true, Window: warm}

	t, b = night(0x0a1636ff, 0x2a4a80ff)
	styles["Cape Town"] = &Style{SkyTop: t, SkyBot: b, StarLine: 180, Moon: true,
		Far: func(d *ebiten.Image, off float64, st *Style) { // Table Mountain, Lion's Head
			c := farColor(st)
			poly(d, c, 20-off, 206, 70-off, 120, 290-off, 116, 340-off, 160, 380-off, 206)
			poly(d, c, 380-off, 206, 430-off, 130, 450-off, 126, 500-off, 206)
			// The tablecloth: cloud lying on the top, spilling over the
			// front in soft tongues.
			for x := 70.0; x < 296; x += 3 {
				r := 6 + 3*math.Sin(x*0.37)
				ellipse(d, x-off, 116-r*0.3, r, r*0.6, rgba(0xd8e0f014), false)
			}
			for x := 86.0; x < 280; x += 6 {
				l := 10 + 10*math.Abs(math.Sin(x*0.13))
				ellipse(d, x-off, 118+l/2, 4, l/2+2, rgba(0xd8e0f00e), false)
			}
		},
		Monuments: []Monument{{520, func(p *Painter) { // the stadium
			p.EC(rgba(0xe8eef8ff), 0, 14, 70, 16, false)
			p.EC(p.s, 0, 12, 64, 12, false)
		}, nil}, {840, func(p *Painter) { // the Clock Tower
			c := rgba(0xb84a3aff)
			p.RC(c, -6, 0, 12, 44)
			p.CC(rgba(0xfff2c0ff), 0, 36, 3)
			p.PC(p.s, -8, 44, 8, 44, 0, 56)
		}, nil}},
		Sil: rgba(0x0c1428ff), Light: warm, Mid: rgba(0x18284eff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xf06a9aff), rgba(0x6ad0a0ff), rgba(0x6a9af0ff), rgba(0xf0d060ff)}, Roof: Flat, RoofCol: rgba(0x6a6a70ff),
		Lights: true, Window: warm}

	t, b = night(0x0c1030ff, 0x3a3060ff)
	styles["Lagos"] = &Style{SkyTop: t, SkyBot: b, StarLine: 140, Moon: true,
		Monuments: []Monument{{340, func(p *Painter) { // the National Theatre
			p.RC(rgba(0x8a8a8aff), -60, 0, 120, 22)
			p.EC(rgba(0xa8a8a0ff), 0, 22, 56, 22, true)
			p.RC(p.s, -56, 20, 112, 3)
		}, nil}, {660, func(p *Painter) { // the towers of the Marina
			for i, d := range [][3]float64{{-50, 18, 80}, {-28, 22, 104}, {-2, 16, 70}, {18, 20, 116}, {42, 16, 86}} {
				tower(p, d[0], d[1], d[2], uint32(i*13+1))
			}
		}, nil}},
		Sil: rgba(0x0e0c20ff), Light: warm, Mid: rgba(0x1e1e42ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xb0a898ff), rgba(0xd8c8a0ff), rgba(0x9ab8c8ff)}, Roof: Gable, RoofCol: rgba(0x7a5a4aff),
		Palms: true, Lights: true, Window: warm}

	// South America.
	t, b = night(0x0a0c30ff, 0x403070ff)
	styles["Rio de Janeiro"] = &Style{SkyTop: t, SkyBot: b, StarLine: 160, Moon: true,
		Monuments: []Monument{{300, func(p *Painter) { // Corcovado and Christ the Redeemer
			p.PC(farColor(styles["Rio de Janeiro"]), -110, 0, -30, 110, -10, 134, 6, 130, 30, 90, 110, 0)
			w := rgba(0xf4f0e8ff)
			p.RC(w, -3, 132, 6, 22)
			p.RC(w, -14, 148, 28, 3)
			p.CC(w, 0, 157, 2.5)
		}, nil}, {720, func(p *Painter) { // Sugarloaf, the cable car
			p.EC(p.s, 0, 0, 32, 92, true)
			p.EC(p.s, -70, 0, 26, 50, true)
			p.LC(rgba(0x6a6a80ff), -70, 50, 0, 92, 1)
			p.RC(rgba(0xff5050ff), -36, 70, 4, 3)
		}, nil}},
		Sil: rgba(0x0c0c22ff), Light: warm, Mid: rgba(0x201c48ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xf06a5aff), rgba(0x5ad0b0ff), rgba(0xf0c050ff), rgba(0x9a7af0ff)}, Roof: Flat, RoofCol: rgba(0x6a5a50ff),
		Palms: true, Lights: true, Window: warm}

	t, b = night(0x0a1232ff, 0x34406aff)
	styles["Buenos Aires"] = &Style{SkyTop: t, SkyBot: b, StarLine: 140, Moon: true,
		Monuments: []Monument{{320, func(p *Painter) { // the Obelisco
			p.PC(rgba(0xe8e4dcff), -7, 0, 7, 0, 4, 112, 0, 122, -4, 112)
			p.RC(rgba(0xffe080ff), -1, 108, 2, 2)
		}, nil}, {660, func(p *Painter) { // the Congress
			c := rgba(0x9aa0a0ff)
			p.RC(c, -60, 0, 120, 36)
			p.Win(-60, 2, 120, 32, 4, warm)
			p.RC(c, -16, 36, 32, 16)
			p.EC(rgba(0x5a9a7aff), 0, 52, 18, 26, true)
			p.RC(c, -2, 76, 4, 10)
		}, nil}, {940, func(p *Painter) { // the Puente de la Mujer
			p.RC(p.s, -60, 0, 120, 4)
			p.LC(rgba(0xe8e4dcff), 0, 4, 40, 70, 3)
			for k := 0.0; k < 6; k++ {
				p.LC(rgba(0xc8c4bcff), 4+k*6, 10+k*10, -20-k*6, 4, 1)
			}
		}, nil}},
		Sil: rgba(0x0c0e22ff), Light: warm, Mid: rgba(0x1c2448ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xd0c4b0ff), rgba(0xb8ac98ff), rgba(0xe0d8c8ff)}, Roof: Mansard, RoofCol: rgba(0x4a5260ff),
		Lights: true, Window: warm}

	// North America.
	t, b = night(0x0a0e24ff, 0x5a4058ff)
	styles["New York"] = &Style{SkyTop: t, SkyBot: b, StarLine: 70,
		Monuments: []Monument{{240, func(p *Painter) { // the Statue of Liberty
			g := rgba(0x6fb7a0ff)
			p.R(-14, 0, 28, 30)
			p.PC(g, -7, 30, 7, 30, 4, 60, -4, 60)
			p.CC(g, 0, 63, 3.5)
			p.RC(g, 3, 58, 2.5, 18)
			p.CC(rgba(0xffd34dff), 4, 79, 3)
			p.CC(rgba(0xffd34d50), 4, 79, 6)
		}, nil}, {470, func(p *Painter) { // the Empire State, red and green for Christmas
			p.R(-18, 0, 36, 64)
			p.Win(-18, 0, 36, 64, 2, warm)
			p.R(-13, 64, 26, 40)
			p.Win(-13, 64, 26, 40, 8, warm)
			p.RC(rgba(0xe03a3aff), -9, 104, 18, 14)
			p.RC(rgba(0x3ac05aff), -6, 118, 12, 10)
			p.RC(rgba(0xe03a3aff), -3, 128, 6, 8)
			p.R(-1, 136, 2, 24)
		}, nil}, {720, func(p *Painter) { // the Chrysler
			p.R(-12, 0, 24, 96)
			p.Win(-12, 0, 24, 96, 6, warm)
			for k := 0.0; k < 5; k++ {
				p.EC(rgba(0xd8dce8ff), 0, 96+k*6, 12-k*2.2, 9-k, true)
				p.EC(p.s, 0, 96+k*6, 10-k*2.2, 7-k, true)
			}
			p.PC(rgba(0xd8dce8ff), -2, 124, 2, 124, 0, 148)
		}, nil}, {960, func(p *Painter) { // the tree at Rockefeller Center
			p.R(-30, 0, 60, 16)
			p.PC(rgba(0x1e6a3aff), -22, 16, 22, 16, 0, 80)
			for k := 0.0; k < 18; k++ {
				h := 18 + math.Mod(k*13.7, 58)
				w := 20 * (1 - (h-16)/64)
				c := []uint32{0xff4040ff, 0xffd040ff, 0x40c0ffff, 0xffffffff}[int(k)%4]
				if p.twinkle(k) {
					p.RC(rgba(c), math.Sin(k*2.3)*w, h, 1.5, 1.5)
				}
			}
			p.CC(rgba(0xfff2a0ff), 0, 82, 3)
		}, nil}},
		Sil: rgba(0x0c0c1cff), Light: warm, Mid: rgba(0x221e3aff), MidLit: rgba(0xffd08aa0),
		Facades: []color.RGBA{rgba(0x6b3b2bff), rgba(0x8a5a3cff), rgba(0x5e4a52ff)}, Roof: Flat, RoofCol: rgba(0x3a3438ff),
		Chimneys: true, Snow: true, Lights: true, Window: warm}

	t, b = night(0x0c0e30ff, 0x4a3a68ff)
	styles["Mexico City"] = &Style{SkyTop: t, SkyBot: b, StarLine: 140, Moon: true,
		Far: func(d *ebiten.Image, off float64, st *Style) { // Popocatépetl and Iztaccíhuatl
			c := farColor(st)
			poly(d, c, 0-off, 206, 110-off, 120, 130-off, 118, 240-off, 206)
			snowCap(d, 120-off, 118, 40, 18)
			poly(d, c, 220-off, 206, 280-off, 148, 330-off, 140, 380-off, 150, 450-off, 206)
			snowCap(d, 330-off, 140, 60, 10)
		},
		Monuments: []Monument{{360, func(p *Painter) { // the Angel of Independence
			p.R(-16, 0, 32, 14)
			p.R(-4, 14, 8, 90)
			p.RC(rgba(0xf5c040ff), -3, 104, 6, 8)
			p.PC(rgba(0xf5c040ff), -3, 110, -12, 116, -3, 108)
			p.PC(rgba(0xf5c040ff), 3, 110, 12, 116, 3, 108)
			p.CC(rgba(0xf5c040ff), 0, 115, 2)
		}, nil}, {720, func(p *Painter) { // the Cathedral
			c := rgba(0x8a7a6aff)
			p.RC(c, -60, 0, 120, 44)
			p.Win(-60, 0, 120, 44, 3, warm)
			for _, dx := range []float64{-60, 44} {
				p.RC(c, dx, 44, 16, 30)
				p.EC(c, dx+8, 74, 8, 10, true)
				p.RC(c, dx+7, 84, 2, 6)
			}
			p.EC(c, 0, 44, 14, 16, true)
		}, nil}},
		Sil: rgba(0x0e0c22ff), Light: warm, Mid: rgba(0x221c44ff), MidLit: rgba(0xffc87a90),
		Facades: []color.RGBA{rgba(0xd05a7aff), rgba(0x2fa0a0ff), rgba(0xf0b040ff), rgba(0xe07a40ff)}, Roof: Flat, RoofCol: rgba(0x6a5a4aff),
		Lights: true, Window: warm}

	t, b = night(0x0a1028ff, 0x3a3e64ff)
	styles["San Francisco"] = &Style{SkyTop: t, SkyBot: b, StarLine: 110,
		Far: func(d *ebiten.Image, off float64, st *Style) { // the Marin hills
			farHills(d, off, farColor(st), 210, 30, 56, 44, 60, 30, 20)
		},
		Monuments: []Monument{{260, func(p *Painter) { // the Golden Gate, in International Orange
			orange := rgba(0xc0402cff)
			deep := rgba(0x8a2a1eff)
			const deck, top, span = 58.0, 160.0, 112.0
			// The deck and its truss, the road's lamps along it.
			p.RC(orange, -200, deck, 400, 5)
			p.RC(deep, -200, deck-5, 400, 5)
			for x := -200.0; x < 200; x += 6 {
				p.LC(orange, x, deck-5, x+3, deck, 1)
				p.LC(orange, x+3, deck, x+6, deck-5, 1)
			}
			for x := -196.0; x < 200; x += 9 {
				p.RC(rgba(0xffc860ff), x, deck+5, 1, 1)
			}
			// The cables: the main span dipping to the deck's middle, the
			// side spans down to their anchorages.
			cable := func(x0, h0, x1, h1, sag float64) {
				px, ph := x0, h0
				for k := 1.0; k <= 40; k++ {
					a := k / 40
					x := x0 + (x1-x0)*a
					h := h0 + (h1-h0)*a - sag*4*a*(1-a)
					p.LC(orange, px, ph, x, h, 2)
					px, ph = x, h
				}
			}
			for x := -span + 4; x < span-3; x += 4 {
				a := (x + span) / (2 * span)
				h := top - 6 - (top-6-deck-4)*4*a*(1-a)
				p.RC(rgba(0xa8402cff), x, deck+5, 1, h-deck-5)
			}
			for _, side := range []float64{-1, 1} {
				for x := span + 4; x < 196; x += 4 {
					a := (x - span) / (196 - span)
					h := top - 6 - (top-6-deck-8)*a - 12*4*a*(1-a)
					p.RC(rgba(0xa8402cff), side*x, deck+5, 1, h-deck-5)
				}
			}
			cable(-span, top-6, span, top-6, top-6-deck-4)
			cable(-span, top-6, -198, deck+8, 12)
			cable(span, top-6, 198, deck+8, 12)
			// The towers, stepping in as they rise, their portals between.
			for _, tx := range []float64{-span, span} {
				for _, leg := range []float64{-1, 1} {
					steps := [][3]float64{{0, 62, 5}, {62, 104, 4}, {104, 138, 3.5}, {138, top, 3}}
					for _, st := range steps {
						x := tx + leg*(8-(5-st[2]))
						if leg < 0 {
							x -= st[2]
						}
						p.RC(orange, x, st[0], st[2], st[1]-st[0])
					}
				}
				for _, ph := range []float64{deck + 6, 96, 124, 150} {
					p.RC(orange, tx-6, ph, 12, 7)
					for k := -4.0; k <= 4; k += 2 {
						p.RC(deep, tx+k, ph+1, 1, 5)
					}
				}
				p.RC(orange, tx-7, top, 14, 3)
				p.RC(rgba(0xffe0a0ff), tx-5, top-2, 10, 1)
				// Fog, low round its feet.
				for k := 0.0; k < 5; k++ {
					p.EC(rgba(0xc8d0e030), tx-24+k*12, 10+k*2, 22, 7, false)
				}
			}
		}, func(p *Painter) {
			if p.twinkle(2) {
				p.RC(rgba(0xff3030ff), -113, 164, 2, 2)
				p.RC(rgba(0xff3030ff), 111, 164, 2, 2)
			}
		}}, {720, func(p *Painter) { // the Transamerica Pyramid
			p.PC(rgba(0xd8dce8ff), -12, 0, 12, 0, 0, 132)
			p.PC(p.s, -8, 0, 8, 0, 0, 88)
			p.Win(-8, 0, 16, 60, 4, warm)
			if p.twinkle(2) {
				p.RC(rgba(0xff4040ff), -0.5, 132, 1, 2)
			}
		}, nil}, {920, func(p *Painter) { // Coit Tower on Telegraph Hill
			p.EC(p.s, 0, 0, 60, 34, true)
			p.RC(rgba(0xe8e4dcff), -5, 30, 10, 40)
			p.RC(warm, -5, 66, 10, 3)
		}, nil}},
		Sil: rgba(0x0c0e20ff), Light: warm, Mid: rgba(0x1e2442ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xe8b4c8ff), rgba(0x8ac0d8ff), rgba(0xf0e0a0ff), rgba(0xa0d0a0ff)}, Roof: Gable, RoofCol: rgba(0x5a4a5aff),
		Chimneys: true, Lights: true, Window: warm}

	t, b = night(0x081436ff, 0x2a4a7aff)
	styles["Honolulu"] = &Style{SkyTop: t, SkyBot: b, StarLine: 180, Moon: true,
		Far: func(d *ebiten.Image, off float64, st *Style) { // Diamond Head
			poly(d, farColor(st), 40-off, 206, 140-off, 156, 180-off, 166, 230-off, 150, 290-off, 170, 380-off, 206)
		},
		Monuments: []Monument{{360, func(p *Painter) { // the Aloha Tower
			c := rgba(0xe8e0d0ff)
			p.RC(c, -7, 0, 14, 66)
			p.CC(rgba(0xfff2c0ff), 0, 58, 3)
			p.PC(rgba(0x6a8a6aff), -9, 66, 9, 66, 0, 80)
			p.R(-0.5, 80, 1, 6)
		}, nil}, {660, func(p *Painter) { // palms on the beach
			for _, dx := range []float64{-40, 0, 30, 70} {
				drawPalm(p.dst, p.x+dx, p.base-10, uint32(dx))
			}
		}, nil}},
		Sil: rgba(0x0a1028ff), Light: warm, Mid: rgba(0x162a50ff), MidLit: rgba(0xffd08a90),
		Facades: []color.RGBA{rgba(0xf0d8b8ff), rgba(0xa8d8c8ff), rgba(0xf0b8a8ff)}, Roof: Hip, RoofCol: rgba(0x6a5a50ff),
		Palms: true, Lights: true, Window: warm}
	setupBuildings()
}
