package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

// A city is flown left to right over its rooftops, the skyline and its
// monuments behind. Up and down for the goodies in the air; forward and
// back to keep out of the light of the children still awake; the button
// on a house's column, as Santa passes over it, drops its present.
const (
	scrollSpeed = 66.0 // the rooftops, px a second
	levelLen    = 2900.0
	firstTarget = 560.0
	sleighSpeed = 130.0
	sleighMinX  = 26.0
	sleighMaxX  = 380.0
	sleighMinY  = 30.0
	sleighMaxY  = 168.0
	columnTop   = 16.0
	dropReach   = 11.0  // the bot's old aim: how far off a column it might be
	columnMax   = 38.0  // a column's half width as its window opens
	columnMin   = 11.0  // and on its beat
	passX       = 150.0 // a column's beat is about when it passes here on the screen
	dropWindow  = 1.0   // seconds a column's ring closes before its beat
	dropLate    = 0.35  // and how late after it a press still counts
	lockHold    = 1.5   // seconds a window stays open at least, once the sleigh locks on
	dt          = 1.0 / 60
)

// Target is what a house has for Santa.
type Target int

const (
	NoTarget Target = iota
	Nice            // a chimney or a window waiting for a present
	Naughty         // a child at the window with a torch
)

type House struct {
	X, W    float64 // world x of the left wall, and width
	Top     float64 // screen y of the eave
	Color   color.RGBA
	Kind    int    // the roof's variety, the city's own
	Seed    uint32 // which windows are lit
	Lights  bool   // Christmas lights along the eave
	Special int    // one of the city's special buildings, from 1; 0 a house
	spr     *ebiten.Image

	Target  Target
	TX, TY  float64 // the chimney's top or the window's middle
	Button  Action
	Done    int     // a Nice house: 0 waiting, 1 a present, 2 perfect, -1 missed, -2 wrong button
	Beat    float64 // a Nice house: when its present is to go, seconds into the tune
	NoTorch bool    // easy: the child only peeks
	Opened  float64 // when the sleigh locked on, opening its window early; 0 if not
	Shut    float64 // when a window opened so closes

	// A Naughty house's child: dark for Off, at the window for Warn, the
	// torch up for On, round and round from Phase.
	Off, Warn, On, Phase float64
	Hit                  bool
	hitAt                float64
}

// lamp is where a child's torch is at time t: 0 off, 1 at the window, 2 up.
func (h *House) lamp(t float64) int {
	l, _ := h.lampAt(t)
	return l
}

type GoodieKind int

const (
	Candy GoodieKind = iota
	Cookie
	Milk
)

var goodieScore = [...]int{10, 25, 25}

type Goodie struct {
	X, Y float64
	Kind GoodieKind
	Got  bool
}

type Falling struct {
	X0, Y0, X1, Y1 float64 // world
	T              float64
	House          *House
}

type Popup struct {
	X, Y float64 // world x, screen y
	Text string
	Col  color.RGBA
	T    float64
}

type Flake struct{ X, Y, V, S float64 }

type Flight struct {
	run   *Run
	city  int
	style *Style
	rng   *rand.Rand

	t, cam   float64 // seconds flown; the rooftops' scroll
	tune     string  // the carol playing, and its clock: the music's own when
	songT    float64 // it's playing, kept in step
	sx, sy   float64 // the sleigh on the screen
	invuln   float64
	flash    float64
	hoCool   float64
	peekCool float64   // till a child at the window may say so again
	lock     *House    // the column the sleigh's held over, its present to go
	tut      *Tutorial // the tutorial, when this flight is it
	done     float64   // seconds since the last house went by

	houses  []House
	mid     []House // the skyline behind, at half speed
	goodies []Goodie
	falling []Falling
	popups  []Popup
	flakes  []Flake
	stars   []Flake

	res CityResult
}

func NewFlight(r *Run, ci int) *Flight {
	f := &Flight{run: r, city: ci, style: styleFor(cities[ci].Name), sx: -70, sy: 90}
	f.rng = rand.New(rand.NewPCG(r.Seed, uint64(ci)*7919+17))
	f.generate(r.Difficulty())
	f.tune = flightTune(r, ci)
	f.setBeats()
	return f
}

func (f *Flight) generate(diff float64) {
	rng, st := f.rng, f.style
	// The rooftops.
	last := -1000.0
	showcase := 0
	for x := -10.0; x < levelLen+ScreenW; {
		w := 46 + rng.Float64()*44
		h := House{X: x, W: w, Top: 188 + rng.Float64()*28, Kind: rng.IntN(4), Seed: rng.Uint32(),
			Color: st.Facades[rng.IntN(len(st.Facades))], Lights: st.Lights && rng.Float64() < 0.4}
		if *flagShowcase && len(st.Specials) > 0 && x > 60 && (len(f.houses) == 0 || f.houses[len(f.houses)-1].Special == 0) {
			h.Special = 1 + showcase%len(st.Specials)
			showcase++
			sp := st.Specials[h.Special-1]
			w, h.W, h.Top, h.Lights = sp.W, sp.W, ScreenH-sp.H, false
		} else
		// Now and then one of the city's own buildings, never two together.
		if n := len(st.Specials); n > 0 && x > 200 && rng.Float64() < 0.22 && (len(f.houses) == 0 || f.houses[len(f.houses)-1].Special == 0) {
			h.Special = 1 + rng.IntN(n)
			if st.Specials[h.Special-1].NoTarget && rng.Float64() < 0.6 {
				h.Special = 1 + rng.IntN(n)
			}
			sp := st.Specials[h.Special-1]
			w = sp.W
			h.W = w
			h.Top = ScreenH - sp.H
			h.Lights = false
		}
		mid := x + w/2
		// Targets stop short of the end, so each one's window has closed
		// before the city's over.
		if mid > firstTarget && mid < levelLen-280 && mid-last > 96 && !(h.Special > 0 && st.Specials[h.Special-1].NoTarget) {
			roll := rng.Float64()
			naughty := 0.2 + 0.15*diff
			if *flagKids {
				naughty = 1
			}
			switch {
			case roll < naughty:
				h.Target = Naughty
				h.NoTorch = f.run.Easy
				h.TX = mid + (rng.Float64()-0.5)*w*0.3
				h.TY = h.Top + 19
				if h.Special > 0 {
					sp := st.Specials[h.Special-1]
					h.TX, h.TY = x+sp.Win[0], ScreenH-sp.Win[1]
				}
				h.Off = 1.0 + rng.Float64()*0.8 - 0.3*diff
				h.Warn = 0.65 - 0.15*diff
				h.On = 1.1 + rng.Float64()*0.5 + 0.3*diff
				h.Phase = rng.Float64() * 3
				last = mid
			case roll < naughty+0.62:
				h.Target = Nice
				h.Button = faceButtons[rng.IntN(4)]
				if h.Special > 0 {
					sp := st.Specials[h.Special-1]
					h.TX, h.TY = x+sp.Win[0], ScreenH-sp.Win[1]
				} else if st.Chimneys {
					h.TX = x + w*(0.25+0.5*rng.Float64())
					h.TY = h.Top - roofRise(st, &h, h.TX) - 9
				} else {
					h.TX = mid
					h.TY = h.Top + 12
				}
				last = mid
			}
		}
		f.houses = append(f.houses, h)
		x += w + float64(rng.IntN(3))*3
	}
	// The skyline behind: taller, darker, at half speed.
	for x := -10.0; x < levelLen/2+ScreenW; {
		w := 20 + rng.Float64()*40
		f.mid = append(f.mid, House{X: x, W: w, Top: 160 + rng.Float64()*36, Seed: rng.Uint32(), Kind: rng.IntN(3)})
		x += w + rng.Float64()*6
	}
	// Goodies, in little runs: candy canes high, cookies in the middle,
	// milk low over the roofs.
	for x := firstTarget - 120; x < levelLen-60; x += 70 + rng.Float64()*90 {
		switch rng.IntN(5) {
		case 0, 1: // an arc of candy canes
			y0 := 34 + rng.Float64()*40
			n := 4 + rng.IntN(3)
			for k := 0; k < n; k++ {
				a := float64(k) / float64(n-1)
				f.goodies = append(f.goodies, Goodie{X: x + float64(k)*14, Y: y0 + 14*math.Sin(a*math.Pi)*(1-2*float64(rng.IntN(2))), Kind: Candy})
			}
			x += float64(n) * 14
		case 2: // a cookie
			f.goodies = append(f.goodies, Goodie{X: x, Y: 80 + rng.Float64()*40, Kind: Cookie})
		case 3: // milk
			f.goodies = append(f.goodies, Goodie{X: x, Y: 130 + rng.Float64()*30, Kind: Milk})
		case 4: // cookies and milk, one above the other: choose
			f.goodies = append(f.goodies, Goodie{X: x, Y: 78 + rng.Float64()*20, Kind: Cookie},
				Goodie{X: x, Y: 140 + rng.Float64()*20, Kind: Milk})
		}
	}
	for _, g := range f.goodies {
		f.res.GoodiesMax += [...]int{1, 5, 5}[g.Kind]
	}
	for i := 0; i < 70; i++ {
		f.stars = append(f.stars, Flake{X: rng.Float64() * ScreenW, Y: rng.Float64() * 150, S: rng.Float64()})
	}
	if st.Snow {
		for i := 0; i < 90; i++ {
			f.flakes = append(f.flakes, Flake{X: rng.Float64() * ScreenW, Y: rng.Float64() * ScreenH, V: 12 + rng.Float64()*22, S: rng.Float64()})
		}
	}
}

// flightTune is the tune a city's flown to: the night's carols in turn,
// in the city's region's mode.
func flightTune(r *Run, ci int) string {
	return tuneID(fmt.Sprintf("flight%d", len(r.Order)%4), cityMode[cities[ci].Name])
}

// setBeats gives each house a present's going its moment: a note of the
// melody about when its column passes the middle of the screen.
func (f *Flight) setBeats() {
	onsets, length := songFor(f.tune).Onsets()
	prev := -1.0
	for i := range f.houses {
		h := &f.houses[i]
		if h.Target != Nice {
			continue
		}
		want := 0.6 + (h.TX-passX)/scrollSpeed
		best := math.Inf(1)
		for loop := math.Floor(want/length) - 1; loop <= math.Floor(want/length)+1; loop++ {
			for _, o := range onsets {
				t := loop*length + o
				if t > prev+0.6 && t > dropWindow && math.Abs(t-want) < math.Abs(best-want) {
					best = t
				}
			}
		}
		h.Beat = best
		prev = best
	}
}

// halfWidth is how wide a nice house's column is at song time t: wide as
// it opens, narrowing to the beat, the sleigh's to be in it to throw.
func (h *House) halfWidth(t float64) float64 {
	p := clamp((h.Beat-t)/dropWindow, 0, 1)
	return columnMin + (columnMax-columnMin)*p
}

// windowOpen is whether a nice house takes a present at song time t: from
// its column's opening, or the sleigh's locking on if that's sooner, till
// it closes.
func (h *House) windowOpen(t float64) bool {
	from := h.Beat - dropWindow
	if h.Opened > 0 {
		from = math.Min(from, h.Opened)
	}
	return t >= from && t <= h.closes()
}

// closes is when a nice house's window shuts: a little after its beat, or
// lockHold after the sleigh locked on, whichever's later.
func (h *House) closes() float64 { return math.Max(h.Beat+dropLate, h.Shut) }

// grade is how a press so far off a beat went: its words, colour, points,
// and its sound.
func grade(off float64) (string, uint32, int, string) {
	switch off = math.Abs(off); {
	case off <= 0.05:
		return "PERFECT!", 0xffd34dff, 150, "perfect"
	case off <= 0.1:
		return "GREAT", 0x7fdcffff, 125, "great"
	case off <= 0.17:
		return "GOOD", 0x7ee787ff, 100, "good"
	}
	return "OK", 0xb8c4a8ff, 70, "ok"
}

// Update flies a tick; true when the city's done.
func (f *Flight) Update(in *Input) bool {
	f.t += dt
	// The tune's clock: on by the tick, drawn to the music's own.
	f.songT += dt
	if mt, ok := musicTime(); ok && musicID == f.tune {
		if e := mt - f.songT; math.Abs(e) > 0.3 {
			f.songT = mt
		} else {
			f.songT += e * 0.08
		}
	}
	f.cam = math.Max(0, (f.t-0.6)*scrollSpeed)
	if f.tut != nil {
		f.cam = 0
	}
	// The sleigh flies in, then is the player's.
	if f.t < 1.6 {
		f.sx += (110 - f.sx) * 0.06
	} else if f.tut != nil && f.tut.stage == tutAway {
		// Flying off on its own: tutUpdate has it.
	} else {
		x, y := in.Stick()
		f.sy = clamp(f.sy+y*sleighSpeed*dt, sleighMinY, sleighMaxY)
		// Once the sleigh touches a column, it holds to it,
		// up and down still the player's, till its present's gone one
		// way or another.
		if f.lock != nil && f.lock.Done != 0 {
			f.lock = nil
		}
		if f.lock == nil {
			for i := range f.houses {
				h := &f.houses[i]
				// The column as wide as it's drawn: its window's, or the
				// thin beam's before it opens.
				reach := f.lockReach()
				if f.songT >= h.Beat-dropWindow {
					reach = h.halfWidth(f.songT)
				}
				if h.Target == Nice && h.Done == 0 && math.Abs(h.TX-(f.cam+f.sx-6)) <= reach {
					f.lock = h
					if h.Opened == 0 {
						h.Opened = f.songT
						h.Shut = math.Max(h.Beat+dropLate, f.songT+lockHold)
						if f.tut != nil {
							h.Shut = math.Inf(1) // no hurry
						}
					}
					break
				}
			}
		}
		if f.lock != nil {
			want := f.lock.TX - f.cam + 6
			f.sx = clamp(f.sx+(want-f.sx)*0.25, sleighMinX, sleighMaxX)
		} else {
			f.sx = clamp(f.sx+x*sleighSpeed*dt, sleighMinX, sleighMaxX)
		}
	}
	f.invuln = math.Max(0, f.invuln-dt)
	f.flash = math.Max(0, f.flash-dt)
	f.hoCool = math.Max(0, f.hoCool-dt)
	f.peekCool = math.Max(0, f.peekCool-dt)
	// A child coming up to the window, on the screen: Santa says so.
	for i := range f.houses {
		h := &f.houses[i]
		if x := h.TX - f.cam; h.Target != Naughty || x < 40 || x > ScreenW-20 || f.peekCool > 0 {
			continue
		}
		if l, in := h.lampAt(f.t); l == 1 && in < dt && f.rng.Float64() < 0.6 {
			playVoice("peek")
			f.peekCool = 5
		}
	}

	wx := f.cam + f.sx // the sleigh in the world
	dropX := wx - 6    // the sack
	// A face button: a present down the column whose ring is closing, if
	// the sleigh's near enough to throw it; graded by how near the beat.
	for _, b := range faceButtons {
		if !in.Pressed(b) {
			continue
		}
		var hit *House
		for i := range f.houses {
			h := &f.houses[i]
			if h.Target != Nice || h.Done != 0 || math.Abs(h.TX-dropX) > h.halfWidth(f.songT)+6 ||
				!h.windowOpen(f.songT) {
				continue
			}
			if hit == nil || math.Abs(f.songT-h.Beat) < math.Abs(f.songT-hit.Beat) {
				hit = h
			}
		}
		if hit == nil {
			continue
		}
		h := hit
		if b != h.Button && !f.run.Easy && f.tut != nil {
			// The tutorial: no harm done; which button it is, again.
			f.popup(h.TX, f.sy-30, "THE OTHER ONE!", rgba(0x9aa3b8ff))
			playSound("miss")
			break
		}
		if b != h.Button && !f.run.Easy {
			h.Done = -2
			f.popup(h.TX, f.sy-30, "OOPS", rgba(0x9aa3b8ff))
			playSound("miss")
			break
		}
		word, col, pts, snd := grade(f.songT - h.Beat)
		if f.tut != nil {
			word, col, pts, snd = "GREAT JOB!", 0xffd34dff, 150, "perfect"
		}
		h.Done = 1
		if pts == 150 {
			h.Done = 2
			f.res.Perfect++
		}
		f.popup(h.TX, f.sy-30, word, rgba(col))
		f.res.Presents++
		f.res.Score += pts
		f.falling = append(f.falling, Falling{X0: dropX, Y0: f.sy + 2, X1: h.TX, Y1: h.TY, House: h})
		playSound(snd)
		playSound("throw")
		break
	}
	for i := range f.houses {
		h := &f.houses[i]
		switch h.Target {
		case Nice:
			if h.Done == 0 && f.songT > h.closes() {
				h.Done = -1
				f.popup(h.TX, h.TY-14, "MISS", rgba(0x9aa3b8ff))
			}
		case Naughty:
			if h.Hit || f.invuln > 0 || h.lamp(f.t) != 2 {
				continue
			}
			x0, x1, _ := f.beamAt(h, f.sy)
			if f.sx+12 > x0 && f.sx-16 < x1 {
				h.Hit = true
				h.hitAt = f.t
				f.res.Naughty++
				f.res.Score -= 100
				f.invuln = 1.2
				f.flash = 0.5
				f.popup(wx, f.sy-22, "NAUGHTY LIST!", rgba(0xff5a5aff))
				playVoice("naughty", "coal")
				playSound("alarm")
			}
		}
	}
	// Goodies, to anything of the team.
	for i := range f.goodies {
		g := &f.goodies[i]
		if g.Got {
			continue
		}
		gx := g.X - f.cam
		bob := math.Sin(f.t*3+g.X) * 2
		if gx > f.sx-22 && gx < f.sx+60 && math.Abs(g.Y+bob-f.sy) < 12 {
			g.Got = true
			f.res.Score += goodieScore[g.Kind]
			switch g.Kind {
			case Candy:
				f.res.Candy++
			case Cookie:
				f.res.Cookies += 5
			case Milk:
				f.res.Milk += 5
			}
			playSound([]string{"candy", "cookie", "milk"}[g.Kind])
			if f.hoCool <= 0 {
				playSound("hohoho")
				f.hoCool = 2.5
			}
		}
	}
	for i := 0; i < len(f.falling); i++ {
		p := &f.falling[i]
		p.T += dt / 0.45
		if p.T >= 1 {
			f.sparkle(p.X1, p.Y1)
			playSound("chime")
			f.falling = append(f.falling[:i], f.falling[i+1:]...)
			i--
		}
	}
	for i := 0; i < len(f.popups); i++ {
		f.popups[i].T += dt
		if f.popups[i].T > 1.2 {
			f.popups = append(f.popups[:i], f.popups[i+1:]...)
			i--
		}
	}
	for i := range f.flakes {
		fl := &f.flakes[i]
		fl.Y += fl.V * dt
		fl.X += (math.Sin(f.t+fl.S*6)*8 - scrollSpeed*0.6*(0.5+fl.S)) * dt
		if fl.Y > ScreenH {
			fl.Y -= ScreenH
		}
		if fl.X < 0 {
			fl.X += ScreenW
		}
	}
	if f.tut != nil {
		return f.tutUpdate()
	}
	if f.cam > levelLen-ScreenW+140 && len(f.falling) == 0 && f.lock == nil && f.allDropped() {
		f.done += dt
		if f.done == dt {
			f.res.Houses = f.countHouses()
		}
		f.sx += 3
		return f.done > 1.8
	}
	return false
}

// allDropped is whether every house's present has gone, one way or another.
func (f *Flight) allDropped() bool {
	for _, h := range f.houses {
		if h.Target == Nice && h.Done == 0 {
			return false
		}
	}
	return true
}

func (f *Flight) countHouses() int {
	n := 0
	for _, h := range f.houses {
		if h.Target == Nice {
			n++
		}
	}
	return n
}

// Result is how the city went, once it's flown.
func (f *Flight) Result() *CityResult {
	r := f.res
	r.Houses = f.countHouses()
	r.Score = max(r.Score, 0)
	return &r
}

// fakeResult fills the city's result for a look at the results screen.
func (f *Flight) fakeResult() {
	f.res = CityResult{Presents: 10, Perfect: 4, Candy: 22, Cookies: 15, Milk: 10, GoodiesMax: 60, Naughty: 1, Score: 2150}
}

func (f *Flight) popup(x, y float64, s string, c color.RGBA) {
	f.popups = append(f.popups, Popup{X: x, Y: y, Text: s, Col: c})
}

func (f *Flight) sparkle(x, y float64) {
	for k := 0; k < 5; k++ {
		f.popups = append(f.popups, Popup{X: x + float64(k-2)*4, Y: y - float64(k%3)*3, Text: "*", Col: rgba(0xfff3a0ff), T: float64(k) * 0.08})
	}
}

// beamAt is the span of a child's torch at screen height y, and its
// window's screen x.
func (f *Flight) beamAt(h *House, y float64) (float64, float64, float64) {
	x := h.TX - f.cam
	frac := clamp((h.TY-y)/(h.TY-columnTop), 0, 1)
	half := 8 + 9*frac
	return x - half, x + half, x
}

func (f *Flight) Draw(dst *ebiten.Image, keyboard bool) {
	st := f.style
	gradient(dst, 0, 0, ScreenW, ScreenH, st.SkyTop, st.SkyBot)
	for _, s := range f.stars {
		if s.Y > st.StarLine {
			continue
		}
		a := 0.4 + 0.6*math.Abs(math.Sin(f.t*1.3+s.S*20))
		rect(dst, s.X, s.Y, 1, 1, alpha(rgba(0xffffffff), a*0.8))
	}
	if st.Aurora {
		drawAurora(dst, f.t)
	}
	if st.Moon {
		circle(dst, 400, 40, 13, rgba(0xfff8dcff))
		circle(dst, 405, 37, 12, mix(st.SkyTop, rgba(0xfff8dcff), 0.08))
	}
	if st.Far != nil {
		st.Far(dst, f.cam*0.06, st)
	}
	for i := range st.Monuments {
		m := &st.Monuments[i]
		x := m.X - f.cam*0.2
		if x > -200 && x < ScreenW+200 {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(math.Round(x-monOX), 206-monOY)
			dst.DrawImage(monumentSprite(m, st), op)
			if m.Live != nil {
				m.Live(&Painter{dst: dst, x: math.Round(x), base: 206, s: st.Sil, l: st.Light, t: f.t})
			}
		}
	}
	f.drawMid(dst)
	if st.Fog {
		for i := 0; i < 5; i++ {
			y := 150 + float64(i)*12
			rect(dst, 0, y, ScreenW, 14, rgba(0x8a94a8ff&0xffffff00|uint32(10+i*4)))
		}
	}
	f.drawHouses(dst, keyboard)
	f.drawGoodies(dst)
	for _, p := range f.falling {
		x := p.X0 + (p.X1-p.X0)*p.T - f.cam
		y := p.Y0 + (p.Y1-p.Y0)*p.T*p.T
		present(dst, x, y, 3, rgba(0x3fb950ff), rgba(0xe5484dff))
	}
	f.drawSleigh(dst)
	for _, fl := range f.flakes {
		s := 1.0
		if fl.S > 0.7 {
			s = 2
		}
		rect(dst, fl.X, fl.Y, s, s, rgba(0xffffffd0))
	}
	for _, p := range f.popups {
		if p.T < 0 {
			continue
		}
		a := clamp(1.6-p.T*1.4, 0, 1)
		drawTextShadow(dst, p.Text, p.X-f.cam, p.Y-p.T*14, 8, alpha(p.Col, a), AlignCenter)
	}
	f.drawHUD(dst, keyboard)
}

func (f *Flight) drawMid(dst *ebiten.Image) {
	st := f.style
	off := f.cam * 0.5
	for _, h := range f.mid {
		x := h.X - off
		if x > ScreenW || x+h.W < 0 {
			continue
		}
		rect(dst, x, h.Top, h.W, ScreenH-h.Top, st.Mid)
		if h.Kind == 0 {
			rect(dst, x+h.W/2-1, h.Top-8, 2, 8, st.Mid)
		}
		// Windows, a few lit.
		s := h.Seed
		for wy := h.Top + 5; wy < 220; wy += 7 {
			for wx := x + 3; wx < x+h.W-4; wx += 6 {
				s = s*1664525 + 1013904223
				if s>>24 < 40 {
					rect(dst, wx, wy, 2, 3, st.MidLit)
				}
			}
		}
	}
}

func (f *Flight) drawHouses(dst *ebiten.Image, keyboard bool) {
	st := f.style
	// Columns and torches go behind the roofs' fronts but over the sky.
	for i := range f.houses {
		h := &f.houses[i]
		x := h.X - f.cam
		if x > ScreenW+40 || x+h.W < -40 {
			continue
		}
		switch h.Target {
		case Nice:
			f.drawColumn(dst, h, keyboard)
		case Naughty:
			switch h.lamp(f.t) {
			case 1: // about to: the beam's edges, faint, where it'll be
				if h.NoTorch {
					break
				}
				for y := h.TY; y > columnTop; y -= 6 {
					l, r, _ := f.beamAt(h, y)
					rect(dst, l, y, 2, 3, rgba(0xffe9a060))
					rect(dst, r-2, y, 2, 3, rgba(0xffe9a060))
				}
			}
		}
	}
	for i := range f.houses {
		h := &f.houses[i]
		x := h.X - f.cam
		if x > ScreenW+10 || x+h.W < -10 {
			continue
		}
		if h.spr == nil {
			h.spr = houseSprite(h, st)
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(math.Round(x)-houseOX, h.Top-houseOY)
		dst.DrawImage(h.spr, op)
		if h.Lights {
			drawLights(dst, st, h, math.Round(x), f.t)
		}
		if h.Target == Naughty {
			f.drawChild(dst, h)
		}
	}
	// Torchlight over everything but the sleigh.
	for i := range f.houses {
		h := &f.houses[i]
		if x := h.TX - f.cam; h.Target == Naughty && x > -40 && x < ScreenW+40 && h.lamp(f.t) == 2 {
			f.drawBeam(dst, h)
		}
	}
}

func (f *Flight) drawColumn(dst *ebiten.Image, h *House, keyboard bool) {
	x := h.TX - f.cam
	fade := 1.0
	switch h.Done {
	case 1, 2:
		return
	case -1, -2:
		fade = 0.25
	}
	pulse := 0.8 + 0.2*math.Sin(f.t*6)
	_, c := glyph(h.Button, keyboard)
	col := rgba(c)
	y := columnTop + 14 + math.Sin(f.t*3+h.TX)*2
	if f.tut != nil {
		y += 66 // below the tutorial's words, at Santa's height
	}
	p := (h.Beat - f.songT) / dropWindow // 1 as it opens, 0 on the beat
	open := h.Done == 0 && h.windowOpen(f.songT)
	if h.Opened > 0 {
		p = math.Min(p, 1) // opened early: wide till its own narrowing
	}
	if !open && (h.Done != 0 || p > 1) {
		// Waiting, or gone by: a thin beam.
		for k, w := range []float64{7, 4, 1.5} {
			a := []float64{0.10, 0.16, 0.35}[k] * fade * pulse
			glowRect(dst, x-w, columnTop, 2*w, h.TY-columnTop, alpha(col, a))
		}
		if h.Done == 0 {
			drawGlyph(dst, h.Button, keyboard, x, y, 7, 1)
		}
		return
	}
	// Open: wide, narrowing to the beat; brighter with the sleigh in it.
	hw := h.halfWidth(f.songT)
	in := math.Abs(h.TX-(f.cam+f.sx-6)) <= hw
	a := 0.13
	if in {
		a = 0.22
	}
	if h.Opened == 0 {
		a *= clamp((1-p)/0.12, 0, 1)
	}
	glowRect(dst, x-hw, columnTop, 2*hw, h.TY-columnTop, alpha(col, a))
	glowRect(dst, x-hw*0.45, columnTop, hw*0.9, h.TY-columnTop, alpha(col, a*0.8))
	glowRect(dst, x-1.5, columnTop, 3, h.TY-columnTop, alpha(col, 0.5))
	// Its edges, closing in.
	edge := alpha(col, math.Min(1, a*4.5))
	rect(dst, x-hw-1, columnTop, 2, h.TY-columnTop, edge)
	rect(dst, x+hw-1, columnTop, 2, h.TY-columnTop, edge)
	// On the beat, a flash down its length.
	if p <= 0.03 && p > -0.1 {
		glowRect(dst, x-8, columnTop, 16, h.TY-columnTop, alpha(col, 0.45))
	}
	r := 7.0
	if in {
		r = 9
	}
	drawGlyph(dst, h.Button, keyboard, x, y, r, 1)
}

func (f *Flight) drawGoodies(dst *ebiten.Image) {
	for _, g := range f.goodies {
		if g.Got {
			continue
		}
		x := g.X - f.cam
		if x < -10 || x > ScreenW+10 {
			continue
		}
		y := g.Y + math.Sin(f.t*3+g.X)*2
		switch g.Kind {
		case Candy:
			drawCandy(dst, x, y)
		case Cookie:
			circle(dst, x, y, 5, rgba(0xc98b4aff))
			circle(dst, x, y, 4, rgba(0xdda15eff))
			for _, d := range [][2]float64{{-2, -1}, {1, -2}, {2, 1}, {-1, 2}} {
				rect(dst, x+d[0], y+d[1], 1, 1, rgba(0x4a2a12ff))
			}
		case Milk:
			// A milk bottle, its cap blue.
			rect(dst, x-3, y-2, 7, 8, rgba(0xf4f8ffff))
			rect(dst, x-2, y-5, 5, 3, rgba(0xf4f8ffff))
			rect(dst, x-2, y-7, 5, 2, rgba(0x3d8bfdff))
			rect(dst, x-3, y+1, 7, 2, rgba(0x3d8bfdff))
			rect(dst, x+2, y-1, 1, 5, rgba(0xc8d4e8ff))
		}
	}
}

func drawCandy(dst *ebiten.Image, x, y float64) {
	// A hook of red and white.
	for k := 0; k < 5; k++ {
		c := rgba(0xffffffff)
		if k%2 == 0 {
			c = rgba(0xe03a3aff)
		}
		rect(dst, x, y-2+float64(k)*2, 2, 2, c)
	}
	rect(dst, x+1, y-4, 2, 2, rgba(0xe03a3aff))
	rect(dst, x+3, y-4, 2, 2, rgba(0xffffffff))
	rect(dst, x+4, y-2, 2, 2, rgba(0xe03a3aff))
}

// drawSleigh is Santa, his sleigh and sack, and three reindeer ahead,
// Rudolph leading.
func (f *Flight) drawSleigh(dst *ebiten.Image) {
	x, y := math.Round(f.sx), math.Round(f.sy+math.Sin(f.t*4)*1.2)
	if f.invuln > 0 && int(f.invuln*12)%2 == 0 {
		return
	}
	red := rgba(0xd42a2aff)
	if f.flash > 0 {
		red = rgba(0xff8080ff)
	}
	// Reins.
	line(dst, x+10, y-3, x+50, y-6, 1, rgba(0x8a5a2bff))
	for k, rx := range []float64{24, 38, 52} {
		leg := math.Sin(f.t*10 + float64(k))
		drawReindeer(dst, x+rx, y-6+math.Sin(f.t*4+float64(k))*1.5, leg, k == 2)
	}
	// Sack, Santa, sleigh.
	ellipse(dst, x-10, y-6, 7, 7, rgba(0x8a5a2bff), false)
	rect(dst, x-11, y-14, 3, 3, rgba(0x6b4220ff))
	rect(dst, x-3, y-14, 9, 10, red)             // coat
	rect(dst, x-1, y-19, 6, 6, rgba(0xf1c27dff)) // face
	rect(dst, x-2, y-15, 8, 5, rgba(0xffffffff)) // beard
	rect(dst, x-2, y-22, 7, 4, red)              // hat
	rect(dst, x+4, y-24, 3, 3, red)              // its tip
	rect(dst, x+6, y-25, 2, 2, rgba(0xffffffff)) // bobble
	rect(dst, x-2, y-19, 8, 2, rgba(0xffffffff)) // brim
	poly(dst, red, x-16, y-6, x+12, y-6, x+16, y-10, x+14, y+2, x-14, y+2)
	rect(dst, x-14, y-4, 28, 2, rgba(0xf5d76eff))
	rect(dst, x-16, y+4, 32, 1, rgba(0xf5d76eff))
	rect(dst, x-12, y+2, 1, 2, rgba(0xf5d76eff))
	rect(dst, x+10, y+2, 1, 2, rgba(0xf5d76eff))
	rect(dst, x+16, y+2, 2, 2, rgba(0xf5d76eff))
}

func drawReindeer(dst *ebiten.Image, x, y, leg float64, rudolph bool) {
	brown := rgba(0x8b5a2bff)
	rect(dst, x-5, y-3, 10, 5, brown)
	rect(dst, x+4, y-7, 3, 5, brown)
	rect(dst, x+5, y-9, 5, 3, brown)
	// Antlers.
	rect(dst, x+5, y-12, 1, 3, rgba(0xd8c38aff))
	rect(dst, x+3, y-12, 3, 1, rgba(0xd8c38aff))
	rect(dst, x+7, y-13, 1, 4, rgba(0xd8c38aff))
	// Legs, galloping.
	l := leg * 2
	rect(dst, x-4+l, y+2, 1, 4, brown)
	rect(dst, x-2-l, y+2, 1, 4, brown)
	rect(dst, x+2+l, y+2, 1, 4, brown)
	rect(dst, x+4-l, y+2, 1, 4, brown)
	if rudolph {
		circle(dst, x+10, y-8, 3.5, rgba(0xff303040))
		rect(dst, x+9, y-9, 2, 2, rgba(0xff3030ff))
	} else {
		rect(dst, x+9, y-8, 1, 1, rgba(0x2a1a0aff))
	}
}

func (f *Flight) drawHUD(dst *ebiten.Image, keyboard bool) {
	c := cities[f.city]
	if f.tut != nil {
		f.drawTutorial(dst, keyboard)
		return
	}
	rect(dst, 0, 0, ScreenW, 12, rgba(0x070b1ca0))
	drawText(dst, c.Name, 4, 2, 8, rgba(0xffffffff), AlignLeft)
	if f.run.Easy {
		drawText(dst, "EASY", 4+float64(len(c.Name))*8+8, 2, 8, rgba(0x7ee787ff), AlignLeft)
	}
	houses := 0
	for _, h := range f.houses {
		if h.Target == Nice && h.TX < f.cam+ScreenW {
			houses++
		}
	}
	present(dst, ScreenW/2-30, 6, 3, rgba(0x3fb950ff), rgba(0xe5484dff))
	drawText(dst, fmt.Sprintf("%d/%d", f.res.Presents, houses), ScreenW/2-24, 2, 8, rgba(0xffffffff), AlignLeft)
	drawText(dst, fmt.Sprintf("%d", max(f.res.Score, 0)), ScreenW-4, 2, 8, rgba(0xffd34dff), AlignRight)
	// How far through the city.
	p := clamp(f.cam/(levelLen-ScreenW+140), 0, 1)
	rect(dst, 0, 12, ScreenW*p, 1, rgba(0xffd34dc0))
	// The city's name, big, as Santa arrives.
	if f.t < 2.2 {
		a := clamp(2.2-f.t, 0, 1)
		drawTextShadow(dst, c.Name, ScreenW/2, 70, 16, alpha(rgba(0xffffffff), a), AlignCenter)
		drawTextShadow(dst, c.Country, ScreenW/2, 92, 8, alpha(rgba(0xbcd3ffff), a), AlignCenter)
	}
	if f.done > 0 {
		drawTextShadow(dst, "On to the next!", ScreenW/2, 80, 16, rgba(0xffd34dff), AlignCenter)
	}
}

func drawAurora(dst *ebiten.Image, t float64) {
	for x := 0.0; x < ScreenW; x += 2 {
		y := 40 + 18*math.Sin(x/60+t*0.3) + 8*math.Sin(x/23-t*0.5)
		h := 30 + 14*math.Sin(x/37+t*0.7)
		for k := 0.0; k < h; k += 2 {
			a := (1 - k/h) * 0.35
			rect(dst, x, y+k, 2, 2, alpha(mix(rgba(0x48f0a0ff), rgba(0x8a5cffff), k/h), a))
		}
	}
}
