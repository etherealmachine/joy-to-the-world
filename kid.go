package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The child still awake, at the window: a pixel sprite drawn a pixel at
// a time so it can move. Dark and curtained while they're in bed; then
// the window lights, a head comes up over the sill and looks left and
// right; then the torch goes up and sweeps the sky. Caught in it, Santa
// gets a grin and a wave.

// lampAt is the child's state at time t and how long it's been in it.
func (h *House) lampAt(t float64) (int, float64) {
	p := math.Mod(t+h.Phase, h.Off+h.Warn+h.On)
	switch {
	case p < h.Off:
		return 0, p
	case p < h.Off+h.Warn:
		return 1, p - h.Off
	}
	if h.NoTorch { // easy: they peek out a while longer, and back to bed
		return 1, p - h.Off
	}
	return 2, p - h.Off - h.Warn
}

var (
	hairs   = []uint32{0x6b3e26ff, 0xe0b050ff, 0x2a1e1aff, 0xc0582aff, 0x8a5a2aff}
	skins   = []uint32{0xffdbacff, 0xf1c27dff, 0xe0ac69ff, 0xc68642ff, 0x8d5524ff}
	pjs     = [][2]uint32{{0xd83a3aff, 0xf4ece4ff}, {0x3a6ad8ff, 0xf4ece4ff}, {0x2e9a5aff, 0xf0e070ff}, {0x9a5ad8ff, 0xf4ece4ff}}
	sillCol = rgba(0xe8e0d0ff)
)

// torchTip is where the child's torch is, in screen pixels, when it's up.
func (f *Flight) torchTip(h *House) (float64, float64) {
	_, in := h.lampAt(f.t)
	x, y := math.Round(h.TX-f.cam), math.Round(h.TY)
	sway := math.Round(math.Sin(in*2.6) * 1.5)
	return x + 6 + sway, y - 16
}

func (f *Flight) drawChild(dst *ebiten.Image, h *House) {
	x, y := math.Round(h.TX-f.cam), math.Round(h.TY)
	l, in := h.lampAt(f.t)
	caught := h.Hit && f.t-h.hitAt < 1.6
	if caught {
		l = 3
	}
	// The window: 18 by 20, its frame, the room behind lit or not.
	wx, wy := x-9, y-12
	rect(dst, wx-1, wy-1, 20, 22, rgba(0x2a2018ff))
	if l == 0 {
		rect(dst, wx, wy, 18, 20, rgba(0x161b2eff))
		// Curtains drawn.
		rect(dst, wx, wy, 9, 20, rgba(0x3a2438ff))
		rect(dst, wx+9, wy, 9, 20, rgba(0x342032ff))
		rect(dst, wx+8, wy, 1, 20, rgba(0x241626ff))
		rect(dst, wx-2, wy+19, 22, 2, mix(sillCol, rgba(0x000000ff), 0.4))
		return
	}
	for k := 0.0; k < 20; k++ {
		rect(dst, wx, wy+k, 18, 1, mix(rgba(0xffe2a0ff), rgba(0xe8a860ff), k/20))
	}
	// A glow out of the window onto the wall.
	rect(dst, wx-4, wy-3, 26, 26, rgba(0xffd08a18))
	// Curtains open, tied back.
	cur := rgba(0xb0303aff)
	if h.Seed%2 == 0 {
		cur = rgba(0x2e7a4aff)
	}
	poly(dst, cur, wx, wy, wx+4, wy, wx+2, wy+11, wx+3, wy+20, wx, wy+20)
	poly(dst, cur, wx+18, wy, wx+14, wy, wx+16, wy+11, wx+15, wy+20, wx+18, wy+20)
	rect(dst, wx+1, wy+10, 2, 1, rgba(0xf5d76eff))
	rect(dst, wx+15, wy+10, 2, 1, rgba(0xf5d76eff))

	// The child: up over the sill as the light comes on.
	rise := 0.0
	if l == 1 {
		rise = clamp(1-in/0.22, 0, 1) * 11
	}
	look, up := 0.0, false
	switch l {
	case 1: // looking about
		look = math.Round(math.Sin(in*7) * 1.4)
	case 2: // the torch up, eyes up after it
		look = math.Round(math.Sin(in*2.6) * 1)
		up = true
	}
	kx := x - 4 + look*0.5
	ky := y - 8 + math.Round(rise)
	if l == 3 {
		ky += math.Round(math.Abs(math.Sin(f.t*12))) * -1 // a bounce
	}
	f.drawKid(dst, h, kx, ky, look, up, l)
	// The sill, over the child's middle.
	rect(dst, wx-2, wy+19, 22, 2, sillCol)
	rect(dst, wx-2, wy+21, 22, 1, mix(sillCol, rgba(0x000000ff), 0.4))
	// "!" over the head as they spot the sky.
	if l == 1 && in > 0.2 && int(f.t*8)%2 == 0 {
		drawTextShadow(dst, "!", x+11, y-24, 8, rgba(0xff5a5aff), AlignCenter)
	}
}

// drawKid draws the child, (x, y) the top left of the head, 8 by 8.
func (f *Flight) drawKid(dst *ebiten.Image, h *House, x, y, look float64, up bool, l int) {
	s := h.Seed
	hair := rgba(hairs[s%uint32(len(hairs))])
	skin := rgba(skins[(s/7)%uint32(len(skins))])
	pj := pjs[(s/31)%uint32(len(pjs))]
	cap := (s/131)%2 == 0
	px := func(dx, dy, w, hh float64, c color.RGBA) { rect(dst, x+dx, y+dy, w, hh, c) }
	dark := rgba(0x2a1a14ff)

	// Pyjamas, striped, the shoulders.
	px(-2, 8, 12, 6, rgba(pj[0]))
	for dx := -2.0; dx < 10; dx += 3 {
		px(dx, 8, 1, 6, rgba(pj[1]))
	}
	px(3, 8, 2, 1, skin) // the neck

	// The head: skin, rounded, hair at its sides and top.
	px(1, 0, 6, 8, skin)
	px(0, 1, 8, 6, skin)
	px(0, 0, 8, 2, hair)
	px(-1, 1, 1, 4, hair)
	px(8, 1, 1, 4, hair)
	if look != 0 { // the fringe falls the way they look
		px(3+look, 2, 2, 1, hair)
	}
	if cap {
		// A nightcap, its bobble flopping the other way.
		c := rgba(0xd83a3aff)
		px(-1, -2, 10, 2, c)
		px(1, -4, 6, 2, c)
		px(3-look*2, -6, 4, 2, c)
		px(6-look*3, -7, 3, 2, c)
		px(8-look*4, -7, 2, 2, rgba(0xffffffff))
		px(-1, 0, 10, 1, rgba(0xffffffff))
	}

	// Eyes, the way they look; up at the sky with the torch.
	ey := 3.0
	if up {
		ey = 2
	}
	ex := 2 + look
	switch l {
	case 3: // caught Santa: eyes shut in a grin, ^ ^
		px(ex-0.5, ey, 1, 1, dark)
		px(ex+0.5, ey-1, 1, 1, dark)
		px(ex+1.5, ey, 1, 1, dark)
		px(ex+3.5, ey, 1, 1, dark)
		px(ex+4.5, ey-1, 1, 1, dark)
		px(ex+5.5, ey, 1, 1, dark)
	default:
		px(ex, ey, 1, 2, dark)
		px(ex+3, ey, 1, 2, dark)
		px(ex, ey, 1, 1, rgba(0xffffffff))
		px(ex+3, ey, 1, 1, rgba(0xffffffff))
	}
	// Rosy cheeks.
	px(0.5+look*0.5, 5, 1, 1, rgba(0xf08080ff))
	px(6.5+look*0.5, 5, 1, 1, rgba(0xf08080ff))
	// The mouth: a smile, an "o" with the torch, a grin when caught.
	mx := 3 + look
	switch l {
	case 2:
		px(mx, 6, 2, 1, dark)
	case 3:
		px(mx-1, 5, 4, 2, dark)
		px(mx, 6, 2, 1, rgba(0xe05a5aff))
	default:
		px(mx-1, 5, 1, 1, dark)
		px(mx, 6, 2, 1, dark)
		px(mx+2, 5, 1, 1, dark)
	}

	switch l {
	case 2:
		// The torch held up, swaying, its lens lit.
		tx, ty := f.torchTip(h)
		tx -= x
		ty -= y
		px(9, 5, 2, 4, rgba(pj[0]))
		px(9, 3, 2, 2, skin)
		px(tx-1, ty+2, 3, 5, rgba(0x4a4a58ff))
		px(tx-1, ty+2, 1, 5, rgba(0x7a7a88ff))
		px(tx-1, ty, 3, 2, rgba(0xfff4b0ff))
		circle(dst, x+tx+0.5, y+ty+1, 3, rgba(0xfff4b040))
	case 3:
		// A wave.
		a := math.Sin(f.t * 14)
		px(9, 4, 2, 4, rgba(pj[0]))
		px(10+math.Round(a), 1, 2, 3, skin)
		px(-3, 4, 2, 4, rgba(pj[0]))
		px(-4-math.Round(a), 1, 2, 3, skin)
	default:
		// Hands on the sill.
		px(-1, 11, 2, 2, skin)
		px(7, 11, 2, 2, skin)
	}
}

// drawBeam draws a child's torchlight up into the sky, fading as it goes.
func (f *Flight) drawBeam(dst *ebiten.Image, h *House) {
	tx, ty := f.torchTip(h)
	fl := 0.9 + 0.1*math.Sin(f.t*31+h.TX)
	for y := ty; y > columnTop; y -= 4 {
		l, r, cx := f.beamAt(h, y)
		l2, r2, _ := f.beamAt(h, y-4)
		// Narrower near the torch, and from its tip.
		near := clamp((ty-y)/40, 0, 1)
		shift := (tx - cx) * (1 - near)
		k := 0.35 + 0.65*near
		k2 := 0.35 + 0.65*clamp((ty-y+4)/40, 0, 1)
		m, m2 := (l+r)/2+shift, (l2+r2)/2+shift
		hw, hw2 := (r-l)/2*k, (r2-l2)/2*k2
		fade := fl * (1 - 0.55*(ty-y)/(ty-columnTop))
		poly(dst, alpha(rgba(0xffd23cff), 0.8*fade), m-hw, y, m+hw, y, m2+hw2, y-4, m2-hw2, y-4)
		poly(dst, alpha(rgba(0xfff09aff), 0.85*fade), m-hw/2, y, m+hw/2, y, m2+hw2/2, y-4, m2-hw2/2, y-4)
	}
}
