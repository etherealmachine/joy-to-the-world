package main

import (
	"image/color"
	"math"
)

// Special is one of a city's own buildings, set among its houses: a
// church, a pagoda, a brownstone. Painted about its left wall's foot.
type Special struct {
	W, H     float64    // width, and the eave's height above the street
	Win      [2]float64 // the window a present goes in or a child looks out of: across, up
	NoTarget bool       // nobody to visit: a square with its tree
	Draw     func(p *Painter, h *House)
	Mats     map[color.RGBA]Material
}

// grid draws a grid of windows, some lit, in a box.
func grid(p *Painter, dx, h, w, hh, cw, ch, gx, gy float64, seed uint32, frame color.RGBA) {
	s := seed
	for y := h; y+ch <= h+hh; y += ch + gy {
		for x := dx; x+cw <= dx+w; x += cw + gx {
			s = s*1664525 + 1013904223
			c := rgba(0x1a2038ff)
			if s>>24 < 110 {
				c = p.l
			}
			p.RC(c, x, y, cw, ch)
			if frame.A > 0 {
				p.RC(frame, x+cw/2-0.5, y, 1, ch)
			}
		}
	}
}

// arch is a round-topped window or door, lit or dark.
func arch(p *Painter, dx, h, w, hh float64, c color.RGBA) {
	p.RC(c, dx, h, w, hh-w/2)
	p.EC(c, dx+w/2, h+hh-w/2, w/2, w/2, true)
}

func church(stone, roof, glass uint32, white bool) Special {
	st, rf := rgba(stone), rgba(roof)
	return Special{W: 64, H: 54, Win: [2]float64{44, 34},
		Mats: map[color.RGBA]Material{st: Stone, rf: Slate},
		Draw: func(p *Painter, h *House) {
			if white {
				p.RC(st, 0, 0, 64, 54)
			} else {
				p.RC(st, 0, 0, 64, 54)
			}
			p.PC(rf, -2, 54, 66, 54, 52, 70, 22, 70)
			// The tower and its spire.
			p.RC(st, 4, 0, 18, 100)
			p.RC(rgba(0x1a2038ff), 9, 76, 8, 12)
			p.CC(rgba(0xfff2c0ff), 13, 66, 4)
			p.PC(rf, 2, 100, 24, 100, 13, 146)
			p.RC(rgba(0xf5d76eff), 12, 146, 2, 8)
			p.RC(rgba(0xf5d76eff), 10, 150, 6, 2)
			// Stained glass down the nave, the door.
			for i, x := range []float64{28, 38, 50} {
				c := []uint32{0xff6a5aff, 0x6ab0ffff, 0xffd060ff}[(i+int(h.Seed))%3]
				arch(p, x, 14, 5, 22, rgba(glass&0xffffff00|0xff))
				p.RC(rgba(c), x+1, 20, 3, 8)
			}
			arch(p, 8, 0, 10, 16, rgba(0x3a2a1aff))
		}}
}

func setupBuildings() {
	tree := Special{W: 64, H: 4, NoTarget: true, Draw: func(p *Painter, h *House) {
		// A square, its tree lit.
		p.RC(rgba(0x3a3e4aff), 0, 0, 64, 4)
		p.RC(rgba(0x4a3020ff), 30, 4, 4, 8)
		for i := 0.0; i < 4; i++ {
			w := 26 - i*6
			b := 10 + i*17
			p.PC(rgba(0x1e5a32ff), 32-w, b, 32+w, b, 32, b+30)
		}
		s := h.Seed
		for k := 0; k < 30; k++ {
			s = s*1664525 + 1013904223
			hh := 12 + float64(s>>24)/255*68
			w := (26 - (hh-10)*0.3) * (float64(s>>16&0xff)/255*2 - 1)
			c := []uint32{0xff4040ff, 0xffd040ff, 0x60c0ffff, 0xffffffff}[k%4]
			p.RC(rgba(c), 32+w*0.8, hh, 1, 1)
		}
		p.PC(rgba(0xfff2a0ff), 29, 86, 35, 86, 32, 92)
		p.PC(rgba(0xfff2a0ff), 29, 90, 35, 90, 32, 84)
		// Presents round its foot.
		p.RC(rgba(0xe03a3aff), 18, 4, 7, 6)
		p.RC(rgba(0x3a8ae0ff), 40, 4, 8, 5)
		p.RC(rgba(0xf5d76eff), 21, 4, 1, 6)
	}}

	set := func(name string, wall, roof Material, sp ...Special) {
		s := styles[name]
		s.Wall, s.RoofMat = wall, roof
		s.Specials = append(sp, tree)
	}

	// Europe.
	tudor := Special{W: 58, H: 62, Win: [2]float64{30, 44},
		Mats: map[color.RGBA]Material{rgba(0xd8d0bcff): Plaster, rgba(0x3a3f4aff): Slate},
		Draw: func(p *Painter, h *House) {
			plaster, beam := rgba(0xd8d0bcff), rgba(0x2a1c14ff)
			p.RC(plaster, 0, 0, 58, 34)
			p.RC(plaster, -2, 34, 62, 28)
			for x := 0.0; x <= 56; x += 9 {
				p.RC(beam, x, 0, 2, 34)
				p.RC(beam, x-2, 34, 2, 28)
			}
			p.RC(beam, -2, 33, 62, 2)
			for x := 7.0; x < 50; x += 18 {
				p.LC(beam, x, 36, x+9, 60, 1.5)
				p.LC(beam, x+18, 36, x+9, 60, 1.5)
			}
			p.PC(rgba(0x3a3f4aff), -5, 62, 63, 62, 29, 88)
			p.RC(rgba(0x7a3b2eff), 44, 70, 6, 24)
			p.RC(rgba(0xb05a3aff), 44, 94, 2, 3)
			p.RC(rgba(0xb05a3aff), 48, 94, 2, 3)
			grid(p, 5, 6, 48, 20, 7, 9, 8, 4, h.Seed, rgba(0x2a1c14ff))
			grid(p, 4, 40, 50, 16, 7, 8, 8, 4, h.Seed+3, rgba(0x2a1c14ff))
		}}
	set("London", Brick, Slate, church(0x8a8478ff, 0x3a3f4aff, 0x2a3040ff, false), tudor)

	cafe := Special{W: 66, H: 70, Win: [2]float64{33, 52},
		Mats: map[color.RGBA]Material{rgba(0xc9b89aff): Stone, rgba(0x5a6470ff): Slate},
		Draw: func(p *Painter, h *House) {
			stone := rgba(0xc9b89aff)
			p.RC(stone, 0, 0, 66, 70)
			// The café: lit, its awning striped.
			p.RC(rgba(0xffd08aff), 4, 2, 58, 16)
			for x := 6.0; x < 60; x += 12 {
				p.RC(rgba(0x6a3a2aff), x, 2, 1, 16)
			}
			for x := 2.0; x < 64; x += 6 {
				p.RC(rgba(0xc83a3aff), x, 18, 3, 6)
				p.RC(rgba(0xf0e8e0ff), x+3, 18, 3, 6)
			}
			p.PC(rgba(0xc83a3aff), 0, 18, 66, 18, 66, 16, 0, 16)
			// Tall windows, their iron balconies.
			for _, y := range []float64{30, 50} {
				for x := 6.0; x < 62; x += 15 {
					c := rgba(0x1a2038ff)
					if hash2(int(x), int(y)+int(h.Seed))%3 == 0 {
						c = p.l
					}
					p.RC(c, x, y, 7, 13)
					p.RC(rgba(0x1a1a1aff), x-2, y, 11, 1)
					for k := 0.0; k < 11; k += 2 {
						p.RC(rgba(0x1a1a1aff), x-2+k, y, 1, 4)
					}
				}
			}
			p.PC(rgba(0x5a6470ff), -1, 70, 67, 70, 62, 84, 4, 84)
			for x := 10.0; x < 60; x += 18 {
				p.RC(stone, x, 72, 8, 9)
				p.RC(p.l, x+2, 73, 4, 6)
			}
			// A street lamp.
			p.RC(rgba(0x1e3a2aff), -6, 0, 2, 30)
			p.CC(rgba(0xfff0c0ff), -5, 31, 3)
		}}
	set("Paris", Stone, Slate, church(0xd8d0c0ff, 0x5a6470ff, 0x2a3040ff, true), cafe)

	palazzo := Special{W: 74, H: 60, Win: [2]float64{52, 44},
		Mats: map[color.RGBA]Material{rgba(0xd89850ff): Plaster, rgba(0xa0482aff): Tiles},
		Draw: func(p *Painter, h *House) {
			ochre := rgba(0xd89850ff)
			p.RC(ochre, 0, 0, 74, 60)
			for x := 4.0; x < 70; x += 17 {
				arch(p, x, 0, 13, 20, rgba(0x3a2418ff))
				p.RC(rgba(0xffc070ff), x+5, 2, 3, 6)
			}
			for _, y := range []float64{26, 42} {
				for x := 6.0; x < 70; x += 17 {
					p.RC(rgba(0x2e5a3aff), x-3, y, 3, 11)
					p.RC(rgba(0x2e5a3aff), x+7, y, 3, 11)
					c := rgba(0x1a2038ff)
					if hash2(int(x), int(y)+int(h.Seed))%3 == 0 {
						c = p.l
					}
					p.RC(c, x, y, 7, 11)
				}
			}
			p.PC(rgba(0xa0482aff), -4, 60, 78, 60, 70, 68, 4, 68)
			// The campanile beside it.
			p.RC(rgba(0xb86a3aff), 2, 60, 16, 46)
			arch(p, 6, 92, 8, 10, rgba(0x1a1410ff))
			p.CC(rgba(0xf5d76eff), 10, 96, 2)
			p.PC(rgba(0xa0482aff), 0, 106, 20, 106, 10, 120)
		}}
	set("Rome", Plaster, Tiles, church(0xd8c8a8ff, 0xa0482aff, 0x2a3040ff, false), palazzo)

	izba := Special{W: 58, H: 44, Win: [2]float64{29, 24},
		Mats: map[color.RGBA]Material{rgba(0x7a4a2aff): Siding, rgba(0x3d5e4aff): Corrugated},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0x7a4a2aff), 0, 0, 58, 44)
			for _, x := range []float64{8, 38} {
				p.RC(rgba(0xf0ece4ff), x-2, 12, 16, 20)
				p.PC(rgba(0xf0ece4ff), x-3, 32, x+15, 32, x+6, 40)
				c := rgba(0x1a2038ff)
				if hash2(int(x), int(h.Seed))%2 == 0 {
					c = p.l
				}
				p.RC(c, x, 14, 12, 16)
				p.RC(rgba(0x7a4a2aff), x+5, 14, 2, 16)
			}
			p.PC(rgba(0x3d5e4aff), -4, 44, 62, 44, 29, 72)
			p.PC(rgba(0xe8eef8ff), -4, 44, 29, 72, 62, 44, 29, 68)
			p.RC(rgba(0xf0ece4ff), 26, 50, 6, 10)
		}}
	chapel := Special{W: 42, H: 48, Win: [2]float64{21, 30},
		Mats: map[color.RGBA]Material{rgba(0xece6dcff): Plaster},
		Draw: func(p *Painter, h *House) {
			white := rgba(0xece6dcff)
			p.RC(white, 0, 0, 42, 48)
			p.PC(rgba(0x3d5e4aff), -2, 48, 44, 48, 21, 58)
			p.RC(white, 13, 56, 16, 18)
			p.EC(rgba(0xf5c040ff), 21, 82, 10, 12, false)
			p.PC(rgba(0xf5c040ff), 16, 90, 26, 90, 21, 100)
			p.RC(rgba(0xf5d76eff), 20, 100, 2, 8)
			p.RC(rgba(0xf5d76eff), 18, 104, 6, 1)
			arch(p, 16, 0, 10, 16, rgba(0x3a2a1aff))
			arch(p, 6, 22, 5, 14, p.l)
			arch(p, 31, 22, 5, 14, p.l)
		}}
	set("Moscow", Plaster, Corrugated, izba, chapel)

	set("Reykjavik", Corrugated, Corrugated, church(0xf0ece4ff, 0xb0302aff, 0x2a3040ff, true))

	// East Asia.
	pagoda := Special{W: 46, H: 26, Win: [2]float64{23, 16},
		Mats: map[color.RGBA]Material{rgba(0x3e4654ff): Tiles},
		Draw: func(p *Painter, h *House) {
			body, roof := rgba(0xa8402aff), rgba(0x3e4654ff)
			b := 0.0
			for i := 0.0; i < 5; i++ {
				w := 46 - i*6
				hh := 20 - i*2
				x := (46 - w) / 2
				p.RC(body, x+4, b, w-8, hh)
				if i == 0 {
					p.RC(p.l, x+16, b+4, w-32, 10)
				} else {
					p.RC(rgba(0x1a2038ff), x+w/2-2, b+4, 4, hh-8)
				}
				b += hh
				p.PC(roof, x-6, b+2, x+w+6, b+2, x+w-2, b+7, x+2, b+7)
				p.PC(roof, x-6, b+2, x-3, b+5, x-8, b+5)
				p.PC(roof, x+w+6, b+2, x+w+3, b+5, x+w+8, b+5)
				b += 6
			}
			p.RC(rgba(0xf5d76eff), 22, b, 2, 24)
			for k := 3.0; k < 20; k += 4 {
				p.RC(rgba(0xf5d76eff), 20, b+k, 6, 1)
			}
		}}
	shrine := Special{W: 76, H: 30, Win: [2]float64{54, 16},
		Mats: map[color.RGBA]Material{rgba(0x3e4654ff): Tiles},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0x8a6a4aff), 34, 0, 40, 30)
			p.RC(p.l, 40, 6, 28, 14)
			for x := 44.0; x < 68; x += 6 {
				p.RC(rgba(0x8a6a4aff), x, 6, 1, 14)
			}
			p.PC(rgba(0x3e4654ff), 28, 30, 80, 30, 74, 46, 34, 46)
			p.PC(rgba(0x3e4654ff), 26, 34, 30, 30, 28, 36)
			// The torii, vermilion.
			ver := rgba(0xe0402aff)
			p.RC(ver, 4, 0, 3, 40)
			p.RC(ver, 23, 0, 3, 40)
			p.RC(ver, 1, 34, 28, 3)
			p.PC(rgba(0x1a1a1aff), -2, 40, 32, 40, 34, 44, -4, 44)
			p.RC(rgba(0xffd08aff), 12, 6, 6, 8)
			p.RC(rgba(0x1a1a1aff), 14, 0, 2, 6)
		}}
	konbini := Special{W: 60, H: 62, Win: [2]float64{30, 48},
		Mats: map[color.RGBA]Material{rgba(0xd8d4ccff): Plaster},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0xd8d4ccff), 0, 0, 60, 62)
			p.RC(rgba(0xf4f8ffff), 2, 2, 56, 16)
			p.RC(rgba(0x3ac05aff), 0, 18, 60, 2)
			p.RC(rgba(0xf08a2aff), 0, 20, 60, 2)
			p.RC(rgba(0x3a7ae0ff), 0, 22, 60, 2)
			for x := 6.0; x < 56; x += 10 {
				p.RC(rgba(0x8a9aaaff), x, 4, 6, 8)
			}
			grid(p, 4, 30, 52, 28, 8, 8, 6, 4, h.Seed, color.RGBA{})
			for y := 28.0; y < 60; y += 12 {
				p.RC(rgba(0x6a6a70ff), 0, y, 60, 1)
			}
		}}
	set("Tokyo", Plaster, Tiles, pagoda, shrine, konbini)

	hanok := Special{W: 68, H: 30, Win: [2]float64{34, 14},
		Mats: map[color.RGBA]Material{rgba(0x2a2e38ff): Tiles},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0xe8e2d4ff), 4, 0, 60, 30)
			for x := 4.0; x <= 62; x += 14 {
				p.RC(rgba(0x6a3a22ff), x, 0, 3, 30)
			}
			for x := 9.0; x < 60; x += 14 {
				p.RC(rgba(0xffe8b0ff), x, 6, 8, 16)
				p.RC(rgba(0xc8a070ff), x+3, 6, 1, 16)
				p.RC(rgba(0xc8a070ff), x, 13, 8, 1)
			}
			p.PC(rgba(0x2a2e38ff), -8, 34, 0, 30, 68, 30, 76, 34, 70, 42, 62, 48, 6, 48, -2, 42)
			p.RC(rgba(0xe8eef8ff), 6, 48, 56, 2)
		}}
	set("Seoul", Concrete, Tiles, hanok, church(0xc8c8c8ff, 0x3a3e48ff, 0x2a3040ff, false))

	gate := Special{W: 64, H: 34, Win: [2]float64{48, 22},
		Mats: map[color.RGBA]Material{rgba(0x9a2a24ff): Plaster, rgba(0xd8a030ff): Tiles},
		Draw: func(p *Painter, h *House) {
			red := rgba(0x9a2a24ff)
			p.RC(red, 0, 0, 64, 34)
			p.RC(rgba(0x3a1a12ff), 8, 0, 16, 22)
			p.RC(rgba(0xf5d76eff), 15, 6, 2, 2)
			grid(p, 34, 10, 26, 16, 6, 12, 4, 4, h.Seed, rgba(0x6a1a14ff))
			p.PC(rgba(0xd8a030ff), -6, 38, 0, 34, 64, 34, 70, 38, 62, 46, 2, 46)
			// Red lanterns, hung under the eaves.
			for _, x := range []float64{6, 30, 56} {
				p.RC(rgba(0x1a1a1aff), x, 26, 1, 8)
				p.EC(rgba(0xff4a3aff), x+0.5, 24, 4, 3.5, false)
				p.RC(rgba(0xf5d76eff), x, 18, 1, 3)
			}
		}}
	set("Beijing", Brick, Tiles, gate, pagoda)

	neon := Special{W: 52, H: 100, Win: [2]float64{26, 80},
		Mats: map[color.RGBA]Material{rgba(0xb8c0c8ff): Concrete},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0xb8c0c8ff), 0, 0, 52, 100)
			grid(p, 4, 22, 44, 76, 6, 6, 4, 4, h.Seed, color.RGBA{})
			// Air conditioners, the shop below.
			for y := 30.0; y < 96; y += 16 {
				p.RC(rgba(0x8a8a90ff), 40, y, 6, 4)
			}
			p.RC(rgba(0xffe0b0ff), 2, 2, 48, 14)
			// Signs out over the street, in neon.
			for i, s := range [][3]float64{{-10, 30, 40}, {54, 46, 34}, {-10, 76, 18}} {
				c := []uint32{0xff4fa0ff, 0x4fd0ffff, 0xfff04fff}[(i+int(h.Seed))%3]
				p.RC(rgba(0x10101aff), s[0], s[1], 10, s[2])
				p.RC(rgba(c), s[0], s[1], 10, 1)
				p.RC(rgba(c), s[0], s[1]+s[2]-1, 10, 1)
				p.RC(rgba(c), s[0], s[1], 1, s[2])
				p.RC(rgba(c), s[0]+9, s[1], 1, s[2])
				for y := s[1] + 3; y < s[1]+s[2]-4; y += 7 {
					p.RC(rgba(c), s[0]+3, y, 4, 1)
					p.RC(rgba(c), s[0]+4, y, 1, 4)
				}
			}
		}}
	set("Hong Kong", Concrete, Plain, neon)

	// South-east and south Asia, the Gulf.
	wat := Special{W: 70, H: 28, Win: [2]float64{35, 14},
		Mats: map[color.RGBA]Material{rgba(0xc0582aff): Tiles, rgba(0x2e7a4aff): Tiles},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0xf0ece4ff), 4, 0, 62, 28)
			for x := 10.0; x < 62; x += 12 {
				arch(p, x, 6, 6, 14, p.l)
			}
			gold := rgba(0xf5c040ff)
			p.PC(rgba(0xc0582aff), -4, 28, 74, 28, 35, 62)
			p.PC(rgba(0x2e7a4aff), 6, 34, 64, 34, 35, 66)
			p.PC(rgba(0xc0582aff), 14, 42, 56, 42, 35, 72)
			p.LC(gold, -4, 28, 35, 62, 1)
			p.LC(gold, 74, 28, 35, 62, 1)
			p.PC(gold, 35, 70, 37, 70, 39, 80, 36, 76)
			p.PC(gold, -4, 28, -6, 34, -2, 30)
			p.PC(gold, 74, 28, 76, 34, 72, 30)
		}}
	set("Bangkok", Plaster, Tiles, wat)

	starHouse := Special{W: 58, H: 72, Win: [2]float64{30, 54},
		Mats: map[color.RGBA]Material{rgba(0xe8c890ff): Plaster},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0xe8c890ff), 0, 0, 58, 72)
			for _, y := range []float64{8, 30, 52} {
				grid(p, 6, y, 46, 12, 8, 12, 8, 0, h.Seed+uint32(y), color.RGBA{})
				p.RC(rgba(0x5a4a3aff), 0, y-2, 58, 2)
				for x := 0.0; x < 58; x += 3 {
					p.RC(rgba(0x5a4a3aff), x, y-2, 1, 6)
				}
			}
			// Paper star lanterns in the balconies, Mumbai's Christmas.
			for i, x := range []float64{14, 42} {
				for j, y := range []float64{24, 46, 68} {
					c := []uint32{0xff5a4aff, 0xffd040ff, 0x60b0ffff, 0xff7ad0ff}[(i+j+int(h.Seed))%4]
					star(p, x, y, 4, rgba(c))
					p.RC(rgba(c), x-0.5, y-8, 1, 4)
				}
			}
			p.RC(rgba(0x7a6a5aff), -1, 72, 60, 3)
		}}
	set("Mumbai", Plaster, Plain, starHouse, church(0xf0ece4ff, 0x9a9aa0ff, 0x2a3040ff, true))

	windTower := Special{W: 60, H: 40, Win: [2]float64{18, 24},
		Mats: map[color.RGBA]Material{rgba(0xd8c8a0ff): Plaster},
		Draw: func(p *Painter, h *House) {
			sand := rgba(0xd8c8a0ff)
			p.RC(sand, 0, 0, 60, 40)
			for x := 6.0; x < 58; x += 13 {
				arch(p, x, 8, 7, 18, []color.RGBA{p.l, rgba(0x1a2038ff)}[hash2(int(x), int(h.Seed))%2])
			}
			p.RC(sand, 38, 40, 16, 30)
			for x := 40.0; x < 52; x += 3 {
				p.RC(rgba(0x5a4a3aff), x, 46, 1, 18)
			}
			p.RC(rgba(0xc8b890ff), 36, 70, 20, 2)
			p.RC(rgba(0xc8b890ff), -1, 40, 62, 2)
		}}
	mosque := Special{W: 72, H: 36, Win: [2]float64{34, 20},
		Mats: map[color.RGBA]Material{rgba(0xf0ece4ff): Plaster},
		Draw: func(p *Painter, h *House) {
			white := rgba(0xf0ece4ff)
			p.RC(white, 0, 0, 72, 36)
			for x := 8.0; x < 66; x += 12 {
				arch(p, x, 6, 6, 16, p.l)
			}
			p.EC(rgba(0xd8dce8ff), 34, 36, 18, 20, true)
			p.RC(rgba(0xf5d76eff), 33, 56, 2, 6)
			// The minaret, its balcony, the crescent.
			p.RC(white, 62, 0, 7, 96)
			p.RC(rgba(0xd8d4c8ff), 60, 72, 11, 3)
			p.RC(p.l, 63, 76, 5, 4)
			p.PC(white, 62, 96, 69, 96, 65.5, 106)
			p.CC(rgba(0xf5d76eff), 65.5, 110, 2.5)
		}}
	set("Dubai", Plaster, Plain, windTower, mosque)

	mashrabiya := Special{W: 56, H: 66, Win: [2]float64{28, 44},
		Mats: map[color.RGBA]Material{rgba(0xc8a878ff): Plaster},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0xc8a878ff), 0, 0, 56, 66)
			arch(p, 22, 0, 12, 20, rgba(0x3a2418ff))
			// The lattice bay, lamplight through it.
			p.RC(rgba(0x5a3a22ff), 12, 30, 32, 26)
			p.RC(rgba(0xffc070ff), 15, 33, 26, 20)
			for x := 15.0; x < 41; x += 3 {
				p.RC(rgba(0x5a3a22ff), x, 33, 1, 20)
			}
			for y := 33.0; y < 53; y += 3 {
				p.RC(rgba(0x5a3a22ff), 15, y, 26, 1)
			}
			p.RC(rgba(0x4a2a18ff), 10, 56, 36, 3)
			p.RC(rgba(0xb89868ff), -1, 66, 58, 2)
		}}
	mosqueSand := mosque
	mosqueSand.Draw = func(p *Painter, h *House) {
		mosque.Draw(p, h)
	}
	set("Cairo", Plaster, Plain, mashrabiya, mosqueSand)

	// Africa.
	market := Special{W: 72, H: 40, Win: [2]float64{36, 30},
		Mats: map[color.RGBA]Material{rgba(0xb0a898ff): Concrete, rgba(0x7a5a4aff): Corrugated},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0xb0a898ff), 0, 0, 72, 40)
			grid(p, 6, 24, 60, 12, 8, 10, 6, 0, h.Seed, color.RGBA{})
			// Stalls, their awnings striped.
			for i, x := range []float64{2, 26, 50} {
				a := []uint32{0xe03a3aff, 0xf0c030ff, 0x2aa05aff, 0x3a7ae0ff}[(i+int(h.Seed))%4]
				p.RC(rgba(0xffd08aff), x+2, 2, 16, 12)
				for k := 0.0; k < 20; k += 4 {
					p.RC(rgba(a), x+k, 14, 2, 5)
					p.RC(rgba(0xf0ece4ff), x+k+2, 14, 2, 5)
				}
			}
			p.PC(rgba(0x7a5a4aff), -3, 40, 75, 40, 66, 50, 6, 50)
		}}
	set("Lagos", Concrete, Corrugated, market, church(0xe8e4dcff, 0x7a5a4aff, 0x2a3040ff, true))
	set("Nairobi", Plaster, Corrugated, market, church(0xb0a090ff, 0x8a8f96ff, 0x2a3040ff, false))

	capeDutch := Special{W: 66, H: 34, Win: [2]float64{33, 18},
		Mats: map[color.RGBA]Material{rgba(0xf0ece4ff): Plaster, rgba(0x5a4a32ff): Siding},
		Draw: func(p *Painter, h *House) {
			white := rgba(0xf0ece4ff)
			p.RC(white, 0, 0, 66, 34)
			p.PC(rgba(0x5a4a32ff), -3, 34, 69, 34, 60, 52, 6, 52)
			// The gable, its curls.
			p.RC(white, 23, 30, 20, 24)
			p.EC(white, 23, 48, 5, 6, false)
			p.EC(white, 43, 48, 5, 6, false)
			p.EC(white, 33, 56, 7, 6, false)
			arch(p, 28, 36, 10, 12, p.l)
			for _, x := range []float64{6, 50} {
				p.RC(rgba(0x2e6a4aff), x-2, 10, 2, 14)
				p.RC(rgba(0x2e6a4aff), x+10, 10, 2, 14)
				p.RC(p.l, x, 10, 10, 14)
			}
			arch(p, 27, 0, 12, 20, rgba(0x2e6a4aff))
		}}
	set("Cape Town", Plaster, Plain, capeDutch)

	// The Americas.
	favela := Special{W: 64, H: 88, Win: [2]float64{34, 66},
		Mats: map[color.RGBA]Material{rgba(0xa8503aff): Brick},
		Draw: func(p *Painter, h *House) {
			cols := []uint32{0xf06a5aff, 0x5ad0b0ff, 0xf0c050ff, 0x9a7af0ff, 0xa8503aff}
			y := 0.0
			s := h.Seed
			for y < 88 {
				s = s*1664525 + 1013904223
				hh := 18 + float64(s>>28)
				off := float64(s>>24&7) - 3
				c := rgba(cols[(s>>20)%5])
				p.RC(c, off, y, 64-off*2, hh)
				grid(p, off+5, y+4, 54-off*2, hh-8, 6, 7, 8, 4, s, color.RGBA{})
				p.RC(rgba(0x5a4a3aff), off-1, y+hh-1, 66-off*2, 2)
				y += hh
			}
			p.RC(rgba(0x3a6ae0ff), 6, 88, 10, 8)
			p.RC(rgba(0x3a6ae0ff), 44, 88, 8, 6)
		}}
	set("Rio de Janeiro", Plaster, Plain, favela, church(0xf0ece4ff, 0x9a9aa0ff, 0x2a3040ff, true))

	laBoca := Special{W: 54, H: 58, Win: [2]float64{27, 40},
		Draw: func(p *Painter, h *House) {
			cols := []uint32{0x3a7ae0ff, 0xf0c030ff, 0xe03a3aff, 0x2aa05aff}
			for i := 0; i < 3; i++ {
				c := rgba(cols[(i+int(h.Seed))%4])
				p.RC(c, 0, float64(i)*20, 54, 20)
				for x := 0.0; x < 54; x += 2 {
					p.RC(mix(c, rgba(0x000000ff), 0.15), x, float64(i)*20, 1, 20)
				}
				grid(p, 6, float64(i)*20+4, 44, 12, 8, 11, 10, 0, h.Seed+uint32(i), rgba(0xf0ece4ff))
			}
			p.RC(rgba(0x1a1a1aff), -2, 20, 58, 2)
			for x := -2.0; x < 56; x += 3 {
				p.RC(rgba(0x1a1a1aff), x, 20, 1, 6)
			}
			p.PC(rgba(0x6a6a70ff), -3, 58, 57, 58, 54, 64, 0, 64)
		}}
	set("Buenos Aires", Stone, Slate, laBoca, church(0xd8d0c0ff, 0x4a5260ff, 0x2a3040ff, false))

	brownstone := Special{W: 56, H: 80, Win: [2]float64{30, 58},
		Mats: map[color.RGBA]Material{rgba(0x6b3b2bff): Brick},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0x6b3b2bff), 0, 0, 56, 80)
			grid(p, 6, 6, 46, 70, 8, 12, 7, 6, h.Seed, color.RGBA{})
			// The stoop.
			for k := 0.0; k < 5; k++ {
				p.RC(rgba(0x5a3a2aff), 30-k*3, k*3, 18+k*3, 3)
			}
			arch(p, 34, 16, 10, 16, rgba(0x2a1a12ff))
			p.EC(rgba(0x2e8b3aff), 39, 26, 3, 3, false)
			// The fire escape, zigzag.
			iron := rgba(0x101014ff)
			for y := 24.0; y < 78; y += 18 {
				p.RC(iron, 2, y, 22, 1)
				for x := 2.0; x < 24; x += 3 {
					p.RC(iron, x, y, 1, 5)
				}
				p.LC(iron, 4, y, 22, y+18, 1)
			}
			p.RC(rgba(0x3a3438ff), -1, 80, 58, 3)
			// The water tower.
			wood := rgba(0x5a3a22ff)
			p.RC(iron, 34, 83, 1, 8)
			p.RC(iron, 48, 83, 1, 8)
			p.RC(wood, 32, 91, 18, 16)
			p.PC(iron, 31, 107, 51, 107, 41, 115)
		}}
	set("New York", Brick, Plain, brownstone, church(0x8a8478ff, 0x3a3f4aff, 0x2a3040ff, false))

	victorian := Special{W: 56, H: 66, Win: [2]float64{38, 46},
		Mats: map[color.RGBA]Material{rgba(0xe8b4c8ff): Siding, rgba(0x8ac0d8ff): Siding, rgba(0x5a4a5aff): Slate},
		Draw: func(p *Painter, h *House) {
			c := []uint32{0xe8b4c8ff, 0x8ac0d8ff}[h.Seed%2]
			body := rgba(c)
			p.RC(body, 0, 0, 56, 66)
			// The bay, up into a turret.
			p.RC(mix(body, rgba(0xffffffff), 0.1), 2, 0, 20, 82)
			grid(p, 5, 8, 14, 66, 6, 12, 2, 8, h.Seed, rgba(0xf0ece4ff))
			p.PC(rgba(0x5a4a5aff), 0, 82, 24, 82, 12, 104)
			p.RC(rgba(0xf5d76eff), 11, 104, 2, 4)
			grid(p, 30, 26, 22, 36, 8, 12, 4, 8, h.Seed+5, rgba(0xf0ece4ff))
			p.PC(rgba(0x5a4a5aff), 20, 66, 58, 66, 40, 84)
			for x := 24.0; x < 56; x += 4 {
				p.RC(rgba(0xf0ece4ff), x, 64, 2, 2)
			}
			for k := 0.0; k < 4; k++ {
				p.RC(rgba(0x8a7a6aff), 30-k*2, k*3, 14+k*2, 3)
			}
		}}
	set("San Francisco", Siding, Slate, victorian)

	twinTowers := Special{W: 70, H: 46, Win: [2]float64{35, 30},
		Mats: map[color.RGBA]Material{rgba(0xe8c870ff): Plaster},
		Draw: func(p *Painter, h *House) {
			yel := rgba(0xe8c870ff)
			p.RC(yel, 0, 0, 70, 46)
			p.PC(yel, 14, 46, 56, 46, 35, 60)
			arch(p, 29, 0, 12, 22, rgba(0x3a2418ff))
			p.CC(rgba(0x6ab0ffff), 35, 34, 4)
			for _, x := range []float64{0, 56} {
				p.RC(yel, x, 46, 14, 26)
				arch(p, x+4, 54, 6, 12, rgba(0x2a1c14ff))
				p.CC(rgba(0xf5d76eff), x+7, 58, 2)
				p.EC(rgba(0xd0a040ff), x+7, 72, 7, 8, true)
				p.RC(rgba(0xf5d76eff), x+6, 80, 2, 6)
			}
			// Papel picado, strung across.
			for x := 2.0; x < 68; x += 5 {
				c := []uint32{0xff4a7aff, 0x4ad0e0ff, 0xffd040ff, 0x7ae04aff}[int(x/5)%4]
				y := 40 - 4*math.Sin((x-2)/66*math.Pi)
				p.PC(rgba(c), x, y, x+4, y, x+4, y-4, x+2, y-5, x, y-4)
			}
		}}
	set("Mexico City", Plaster, Plain, twinTowers)

	tiki := Special{W: 62, H: 28, Win: [2]float64{31, 14},
		Mats: map[color.RGBA]Material{rgba(0xb08a4aff): Siding, rgba(0x8a6a3aff): Siding},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0x8a6a3aff), 4, 0, 54, 28)
			for x := 4.0; x < 58; x += 4 {
				p.RC(rgba(0x6a4a2aff), x, 0, 1, 28)
			}
			p.RC(p.l, 20, 6, 22, 14)
			p.PC(rgba(0xb08a4aff), -6, 26, 68, 26, 31, 50)
			for x := -4.0; x < 66; x += 4 {
				p.RC(rgba(0x8a6a2aff), x, 24, 1, 4)
			}
			// Tiki torches.
			for _, x := range []float64{-4, 64} {
				p.RC(rgba(0x4a3020ff), x, 0, 2, 26)
				p.EC(rgba(0xff8a2aff), x+1, 30, 3, 5, false)
				p.EC(rgba(0xffe070ff), x+1, 29, 1.5, 3, false)
			}
		}}
	set("Honolulu", Siding, Tiles, tiki)

	// Oceania.
	queenslander := Special{W: 68, H: 40, Win: [2]float64{34, 26},
		Mats: map[color.RGBA]Material{rgba(0xf0ece4ff): Siding, rgba(0xa83a3aff): Corrugated},
		Draw: func(p *Painter, h *House) {
			p.RC(rgba(0xf0ece4ff), 0, 6, 68, 34)
			for x := 2.0; x < 68; x += 8 {
				p.RC(rgba(0x5a4a3aff), x, 0, 2, 6)
			}
			grid(p, 10, 14, 48, 18, 10, 14, 9, 0, h.Seed, rgba(0xf0ece4ff))
			// The verandah, its iron lace.
			p.RC(rgba(0xe8e4dcff), -4, 10, 76, 2)
			for x := -4.0; x < 72; x += 3 {
				p.RC(rgba(0xe8e4dcff), x, 12, 1, 6)
			}
			p.PC(rgba(0xa83a3aff), -6, 40, 74, 40, 52, 58, 16, 58)
			p.PC(rgba(0xa83a3aff), -6, 38, 74, 38, 74, 40, -6, 40)
		}}
	set("Sydney", Brick, Tiles, queenslander, church(0xd8c8a8ff, 0x6a4a3aff, 0x2a3040ff, false))
	set("Auckland", Siding, Corrugated, queenslander, church(0xf0ece4ff, 0xa83a3aff, 0x2a3040ff, true))
}

// star is a five-pointed star, r its points' reach.
func star(p *Painter, dx, h, r float64, c color.RGBA) {
	pts := make([]float64, 0, 20)
	for k := 0; k < 10; k++ {
		a := -math.Pi/2 + float64(k)*math.Pi/5
		rr := r
		if k%2 == 1 {
			rr = r * 0.45
		}
		pts = append(pts, dx+rr*math.Cos(a), h-rr*math.Sin(a))
	}
	p.PC(c, pts...)
}
