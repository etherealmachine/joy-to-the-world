package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Landmarks and houses are drawn once each, into a picture of their own,
// then finished pixel by pixel as a sprite: the moon's light along their
// right and top edges and the shade on their left, the brick, stone or
// tile of what they're made of, and their lights glowing, a halo round
// each. What moves (a light blinking, the Eye turning) is drawn live over.

// Material is what a surface is made of, for its texture.
type Material int

const (
	Plain Material = iota
	Brick
	Stone
	Plaster
	Siding
	Concrete
	Tiles
	Slate
	Corrugated
)

// Finish is how a picture's made into a sprite.
type Finish struct {
	Shade float64                 // how much darker the left of a shape is than its right, 0 to 1
	Mats  map[color.RGBA]Material // the surfaces drawn in these colours
}

func hash2(x, y int) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// noise is -1 to 1, from a pixel.
func noise(x, y int) float64 { return float64(hash2(x, y)&0xffff)/32768 - 1 }

// texture is how much a material darkens or lightens a pixel, about 1.
func texture(m Material, x, y int) float64 {
	switch m {
	case Brick:
		row := y / 3
		off := (row % 2) * 3
		if y%3 == 2 || (x+off)%6 == 5 {
			return 0.74
		}
		return 1 + 0.07*noise((x+off)/6, row)
	case Stone:
		row := y / 5
		off := (row % 2) * 5
		if y%5 == 4 || (x+off)%10 == 9 {
			return 0.84
		}
		return 1 + 0.05*noise((x+off)/10, row) + 0.02*noise(x, y)
	case Plaster:
		return 1 + 0.035*noise(x, y) + 0.05*noise(x/7, y/5)
	case Siding:
		if y%3 == 2 {
			return 0.8
		}
		return 1 + 0.02*noise(x, y)
	case Concrete:
		if x%12 == 0 || y%9 == 0 {
			return 0.86
		}
		return 1 + 0.03*noise(x, y)
	case Tiles:
		if y%3 == 2 {
			return 0.7
		}
		if (x+(y/3)%2*2)%4 == 0 {
			return 0.88
		}
		return 1.04
	case Slate:
		if y%3 == 2 {
			return 0.78
		}
		if (x+(y/3)%2*3)%6 == 0 {
			return 0.86
		}
		return 1 + 0.04*noise(x, y)
	case Corrugated:
		if x%2 == 0 {
			return 0.86
		}
		return 1.04
	}
	return 1 + 0.025*noise(x, y)
}

var moonlight = [3]float64{0.80, 0.86, 1.0}

// bake finishes a picture into a sprite.
func bake(src *ebiten.Image, fin Finish) *ebiten.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	pix := make([]byte, 4*w*h)
	src.ReadPixels(pix)
	at := func(x, y int) int { return 4 * (y*w + x) }
	solid := func(x, y int) bool {
		if x < 0 || y < 0 || x >= w || y >= h {
			return false
		}
		return pix[at(x, y)+3] > 200
	}
	// A light is a bright pixel: a window, a lamp, floodlit stone.
	lit := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := at(x, y)
			if pix[i+3] > 200 {
				r, g, bl := float64(pix[i]), float64(pix[i+1]), float64(pix[i+2])
				// Warm and bright, or nearly white: a lamp, a lit window,
				// gold. White walls are only bright, and are shaded.
				lum := 0.3*r + 0.55*g + 0.15*bl
				lit[y*w+x] = (lum > 200 && r-bl > 40) || lum > 244
			}
		}
	}
	out := make([]float64, 4*w*h)
	for y := 0; y < h; y++ {
		// Runs of solid across the row, shaded left to right.
		x := 0
		for x < w {
			if !solid(x, y) {
				i := at(x, y)
				for k := 0; k < 4; k++ {
					out[i+k] = float64(pix[i+k])
				}
				x++
				continue
			}
			x0 := x
			for x < w && solid(x, y) {
				x++
			}
			n := x - x0
			for xx := x0; xx < x; xx++ {
				i := at(xx, y)
				r, g, bl := float64(pix[i]), float64(pix[i+1]), float64(pix[i+2])
				if lit[y*w+xx] {
					out[i], out[i+1], out[i+2], out[i+3] = r, g, bl, 255
					continue
				}
				f := 1.0
				if n >= 4 {
					u := float64(xx-x0) / float64(n-1)
					f = 1 - fin.Shade + fin.Shade*1.25*u
				}
				m := Plain
				if fin.Mats != nil {
					m = fin.Mats[color.RGBA{pix[i], pix[i+1], pix[i+2], pix[i+3]}]
				}
				f *= texture(m, xx, y)
				// Shadow on the left and the bottom edges, moonlight on the
				// right and the top.
				if !solid(xx-1, y) {
					f *= 0.72
				}
				rim := 0.0
				if !solid(xx+1, y) {
					rim += 0.32
				}
				if !solid(xx, y-1) {
					rim += 0.38
				}
				r, g, bl = r*f, g*f, bl*f
				if rim > 0 {
					r += (moonlight[0]*255 - r) * rim * 0.6
					g += (moonlight[1]*255 - g) * rim * 0.6
					bl += (moonlight[2]*255 - bl) * rim * 0.6
				}
				out[i], out[i+1], out[i+2], out[i+3] = r, g, bl, 255
			}
		}
	}
	// Halos round the lights: a box blur, twice, of the lights alone.
	halo := make([]float64, 3*w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if lit[y*w+x] {
				i := at(x, y)
				halo[3*(y*w+x)] = float64(pix[i])
				halo[3*(y*w+x)+1] = float64(pix[i+1])
				halo[3*(y*w+x)+2] = float64(pix[i+2])
			}
		}
	}
	for pass := 0; pass < 2; pass++ {
		halo = boxBlur(halo, w, h, 3)
	}
	for p := 0; p < w*h; p++ {
		i := 4 * p
		hr, hg, hb := halo[3*p]*0.55, halo[3*p+1]*0.55, halo[3*p+2]*0.55
		a := out[i+3]
		out[i] += hr
		out[i+1] += hg
		out[i+2] += hb
		out[i+3] = math.Max(a, math.Max(hr, math.Max(hg, hb)))
	}
	res := make([]byte, 4*w*h)
	for i, v := range out {
		res[i] = uint8(clamp(v, 0, 255))
	}
	// Premultiplied: no colour above its alpha.
	for i := 0; i < len(res); i += 4 {
		for k := 0; k < 3; k++ {
			if res[i+k] > res[i+3] {
				res[i+k] = res[i+3]
			}
		}
	}
	img := ebiten.NewImage(w, h)
	img.WritePixels(res)
	return img
}

func boxBlur(src []float64, w, h, r int) []float64 {
	tmp := make([]float64, len(src))
	dst := make([]float64, len(src))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var s [3]float64
			n := 0
			for k := -r; k <= r; k++ {
				if xx := x + k; xx >= 0 && xx < w {
					j := 3 * (y*w + xx)
					s[0], s[1], s[2] = s[0]+src[j], s[1]+src[j+1], s[2]+src[j+2]
					n++
				}
			}
			j := 3 * (y*w + x)
			tmp[j], tmp[j+1], tmp[j+2] = s[0]/float64(n), s[1]/float64(n), s[2]/float64(n)
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var s [3]float64
			n := 0
			for k := -r; k <= r; k++ {
				if yy := y + k; yy >= 0 && yy < h {
					j := 3 * (yy*w + x)
					s[0], s[1], s[2] = s[0]+tmp[j], s[1]+tmp[j+1], s[2]+tmp[j+2]
					n++
				}
			}
			j := 3 * (y*w + x)
			dst[j], dst[j+1], dst[j+2] = s[0]/float64(n), s[1]/float64(n), s[2]/float64(n)
		}
	}
	return dst
}

// Landmarks are baked on a canvas this size, their foot's middle at
// (monOX, monOY).
const (
	monW, monH   = 400, 214
	monOX, monOY = 200, 208
)

var monSprites = map[*Monument]*ebiten.Image{}

func monumentSprite(m *Monument, st *Style) *ebiten.Image {
	if s, ok := monSprites[m]; ok {
		return s
	}
	c := ebiten.NewImage(monW, monH)
	m.Draw(&Painter{dst: c, x: monOX, base: monOY, s: st.Sil, l: st.Light})
	s := bake(c, Finish{Shade: 0.38})
	c.Deallocate()
	monSprites[m] = s
	return s
}

// House sprites: the house's left wall at houseOX, its eave houseOY down,
// room above for a roof, a chimney, a steeple.
const (
	houseOX = 12
	houseOY = 130
)

func houseSprite(h *House, st *Style) *ebiten.Image {
	w := int(h.W) + 2*houseOX
	ht := houseOY + int(ScreenH-h.Top) + 1
	c := ebiten.NewImage(w, ht)
	hh := *h
	hh.Top = houseOY
	hh.TY = h.TY - h.Top + houseOY
	hh.Lights = false
	mats := map[color.RGBA]Material{}
	if h.Special > 0 {
		sp := st.Specials[h.Special-1]
		p := &Painter{dst: c, x: houseOX, base: float64(ht), s: st.Sil, l: st.Window}
		sp.Draw(p, &hh)
		if h.Target == Nice {
			openWindow(c, houseOX+sp.Win[0], float64(ht)-sp.Win[1], mix(h.Color, rgba(0x000000ff), 0.45))
		}
		for k, v := range sp.Mats {
			mats[k] = v
		}
	} else {
		drawHouse(c, st, &hh, houseOX, 0)
		mats[mix(h.Color, rgba(0x000000ff), 0.45)] = st.Wall
		mats[mix(st.RoofCol, rgba(0x000000ff), 0.25)] = st.RoofMat
	}
	s := bake(c, Finish{Shade: 0.12, Mats: mats})
	c.Deallocate()
	return s
}

// openWindow is a window open for a present: warm, a wreath over it.
func openWindow(dst *ebiten.Image, x, y float64, frame color.RGBA) {
	rect(dst, x-6, y-7, 12, 14, rgba(0xffd98aff))
	rect(dst, x-1, y-7, 1, 14, frame)
	ellipse(dst, x, y-11, 4, 3, rgba(0x2e8b3aff), false)
	ellipse(dst, x, y-11, 2, 1.5, frame, false)
	rect(dst, x-1, y-9, 2, 2, rgba(0xe03a3aff))
}
