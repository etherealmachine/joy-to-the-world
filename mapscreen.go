package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The map is the world flat, longitude across and latitude up, a degree
// a pixel and a third, from the high Arctic to Cape Horn.
const (
	mapTop    = 30.0
	mapScale  = ScreenW / 360.0
	mapLatTop = 79.0
	mapLatBot = -57.0
)

func project(lat, lon float64) (float64, float64) {
	return (lon + 180) * mapScale, mapTop + (mapLatTop-lat)*mapScale
}

func unprojectLat(y float64) float64 { return mapLatTop - (y-mapTop)/mapScale }

var mapBottom = mapTop + (mapLatTop-mapLatBot)*mapScale

// MapScreen is the world between cities: where the dawn is, where Santa's
// been, and the next city to choose.
type MapScreen struct {
	run  *Run
	base *ebiten.Image
	sel  int
	// shownT is the hour the map shows, catching up with the run's after
	// a city, the dawn sweeping on.
	shownT   float64
	repeat   int
	t        int
	overWait int
}

var oceanTop, oceanBot = rgba(0x0b1638ff), rgba(0x0e2048ff)
var landNight = rgba(0x23365aff)
var coast = rgba(0x4d6a96ff)

func NewMapScreen(r *Run) *MapScreen {
	m := &MapScreen{run: r, shownT: r.T, sel: -1}
	m.base = ebiten.NewImage(ScreenW, ScreenH)
	b := m.base
	gradient(b, 0, mapTop, ScreenW, mapBottom-mapTop, oceanTop, oceanBot)
	// The graticule, faint, every 30°.
	for lon := -150.0; lon < 180; lon += 30 {
		x, _ := project(0, lon)
		for y := mapTop; y < mapBottom; y += 3 {
			rect(b, x, y, 1, 1, rgba(0x1a2c5aff))
		}
	}
	for lat := -30.0; lat <= 60; lat += 30 {
		_, y := project(lat, 0)
		for x := 0.0; x < ScreenW; x += 3 {
			rect(b, x, y, 1, 1, rgba(0x1a2c5aff))
		}
	}
	shapes := func(list [][]float64, fill color.RGBA, stroke bool) {
		for _, s := range list {
			pts := make([]float64, 0, len(s))
			for i := 0; i+1 < len(s); i += 2 {
				x, y := project(s[i+1], s[i])
				pts = append(pts, x, y)
			}
			if stroke {
				outline(b, coast, pts)
			} else {
				poly(b, fill, pts...)
			}
		}
	}
	shapes(land, coast, true)
	shapes(land, landNight, false)
	shapes(seas, oceanBot, false)
	return m
}

// outline strokes a closed shape a pixel wide, a pixel out from its fill.
func outline(dst *ebiten.Image, c color.Color, pts []float64) {
	var p vector.Path
	for i := 0; i+1 < len(pts); i += 2 {
		if i == 0 {
			p.MoveTo(float32(pts[i]), float32(pts[i+1]))
		} else {
			p.LineTo(float32(pts[i]), float32(pts[i+1]))
		}
	}
	p.Close()
	op := &vector.DrawPathOptions{}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 2, LineJoin: vector.LineJoinRound}, op)
}

// Enter comes back to the map, the dawn catching up with the hour.
func (m *MapScreen) Enter() {
	m.t = 0
	m.overWait = 0
	if m.sel < 0 || !m.run.Open(m.sel) {
		m.sel = m.urgent()
	}
}

// urgent is the open city the dawn reaches first, or -1.
func (m *MapScreen) urgent() int {
	best, bt := -1, math.Inf(1)
	for i, c := range cities {
		if m.run.Open(i) && c.Sunrise() < bt {
			best, bt = i, c.Sunrise()
		}
	}
	return best
}

// Update returns a city to fly to, or -1 when the night's over, and true.
func (m *MapScreen) Update(in *Input) (int, bool) {
	// The tune for the city picked, made while the player decides.
	if m.sel >= 0 {
		ensureTune(flightTune(m.run, m.sel))
	}
	m.t++
	if m.shownT < m.run.T {
		// The dawn sweeps on, an hour in about half a second.
		m.shownT = math.Min(m.run.T, m.shownT+1.0/30)
		if m.shownT >= m.run.T && (m.sel < 0 || !m.run.Open(m.sel)) {
			m.sel = m.urgent()
		}
		return 0, false
	}
	if m.run.Over() {
		m.overWait++
		if m.overWait > 60 && (in.Pressed(BtnA) || m.overWait > 240) {
			return -1, true
		}
		return 0, false
	}
	x, y := in.Stick()
	if math.Hypot(x, y) > 0.5 {
		if m.repeat <= 0 {
			if j := m.step(x, y); j >= 0 {
				m.sel = j
				playSound("tick")
			}
			if m.repeat < 0 {
				m.repeat = 8
			} else {
				m.repeat = 16
			}
		} else {
			m.repeat--
		}
	} else {
		m.repeat = 0
	}
	if in.Pressed(BtnA) && m.sel >= 0 && m.run.Open(m.sel) {
		playSound("go")
		return m.sel, true
	}
	return 0, false
}

// step is the open city nearest the way the stick points from the one
// chosen, or -1.
func (m *MapScreen) step(dx, dy float64) int {
	d := math.Hypot(dx, dy)
	dx, dy = dx/d, dy/d
	sx, sy := project(cities[m.sel].Lat, cities[m.sel].Lon)
	best, bc := -1, math.Inf(1)
	for i, c := range cities {
		if i == m.sel || !m.run.Open(i) {
			continue
		}
		x, y := project(c.Lat, c.Lon)
		vx, vy := x-sx, y-sy
		along := vx*dx + vy*dy
		if along <= 0 {
			continue
		}
		perp := math.Abs(vx*dy - vy*dx)
		if perp > along*1.6 {
			continue
		}
		if cost := along + 2*perp; cost < bc {
			best, bc = i, cost
		}
	}
	return best
}

func (m *MapScreen) Draw(dst *ebiten.Image, keyboard bool) {
	dst.Fill(rgba(0x070b1cff))
	dst.DrawImage(m.base, nil)
	m.drawDay(dst)
	m.drawCities(dst)
	m.drawHUD(dst)
}

// drawDay lights the morning east of the dawn, a band of sunrise at its edge.
func (m *MapScreen) drawDay(dst *ebiten.Image) {
	for y := mapTop; y < mapBottom; y += 2 {
		lat := unprojectLat(y + 1)
		lon := dawnLon(lat, m.shownT)
		x, _ := project(lat, lon)
		if x >= ScreenW {
			continue
		}
		x = math.Max(0, x)
		rect(dst, x, y, ScreenW-x, 2, rgba(0x7fa6d455))
		rect(dst, x, y, 3, 2, rgba(0xffb35cd0))
		rect(dst, x-2, y, 2, 2, rgba(0xff7a4a70))
		rect(dst, x+3, y, 4, 2, rgba(0xffe1a060))
	}
}

func (m *MapScreen) drawCities(dst *ebiten.Image) {
	for i, c := range cities {
		if !m.run.In[i] {
			continue
		}
		x, y := project(c.Lat, c.Lon)
		switch {
		case m.run.Done[i] != nil:
			present(dst, x, y, 2.5, rgba(0x3fb950ff), rgba(0xf5d76eff))
		case m.shownT >= c.Sunrise():
			circle(dst, x, y, 2, rgba(0x6b6f80ff))
		default:
			tw := 0.75 + 0.25*math.Sin(float64(m.t)/8+float64(i))
			circle(dst, x, y, 3, alpha(rgba(0xfff3c4ff), 0.25*tw))
			circle(dst, x, y, 1.6, alpha(rgba(0xfff3c4ff), tw))
		}
	}
	// Santa, at the last city or the Pole.
	sx, sy := ScreenW/2.0, mapTop+4
	if m.run.Last >= 0 {
		sx, sy = project(cities[m.run.Last].Lat, cities[m.run.Last].Lon)
	}
	if m.sel >= 0 && m.shownT >= m.run.T && !m.run.Over() {
		c := cities[m.sel]
		x, y := project(c.Lat, c.Lon)
		// The way there, dotted.
		n := int(math.Hypot(x-sx, y-sy) / 5)
		for k := 1; k < n; k++ {
			f := float64(k) / float64(n)
			if (k+m.t/6)%2 == 0 {
				rect(dst, sx+(x-sx)*f, sy+(y-sy)*f, 1, 1, rgba(0xfff3c4c0))
			}
		}
		r := 5 + math.Sin(float64(m.t)/6)
		vector.StrokeCircle(dst, float32(x), float32(y), float32(r), 1, rgba(0xffd34dff), false)
		lx := clamp(x, 40, ScreenW-40)
		ly := y - 16
		if ly < mapTop+2 {
			ly = y + 8
		}
		w := textWidth(c.Name, 8) + 6
		rect(dst, lx-w/2, ly-1, w, 10, rgba(0x0b1030d0))
		drawText(dst, c.Name, lx, ly, 8, rgba(0xffffffff), AlignCenter)
	}
	drawSleighIcon(dst, sx, sy, m.t)
}

func (m *MapScreen) drawHUD(dst *ebiten.Image) {
	r := m.run
	rect(dst, 0, 0, ScreenW, mapTop-2, rgba(0x070b1cff))
	drawText(dst, "JOY TO THE WORLD", 6, 8, 8, rgba(0xe5484dff), AlignLeft)
	h, mm := hm(m.shownT)
	drawText(dst, fmt.Sprintf("NIGHT %d:%02d", h, mm), ScreenW/2, 8, 8, rgba(0xbcd3ffff), AlignCenter)
	drawText(dst, fmt.Sprintf("%d", r.Score), ScreenW-6, 8, 8, rgba(0xffd34dff), AlignRight)

	y := mapBottom + 4
	panel(dst, 4, y, ScreenW-8, ScreenH-y-4)
	if m.run.Over() && m.shownT >= r.T {
		drawText(dst, "The sun is up everywhere.", ScreenW/2, y+10, 8, rgba(0xffe1a0ff), AlignCenter)
		drawText(dst, "Home to the North Pole!", ScreenW/2, y+24, 8, rgba(0xffffffff), AlignCenter)
	} else if m.sel >= 0 {
		c := cities[m.sel]
		drawText(dst, c.Name, 12, y+8, 8, rgba(0xffffffff), AlignLeft)
		drawText(dst, c.Country, 12, y+20, 8, rgba(0x8fa3c8ff), AlignLeft)
		left := c.Sunrise() - m.shownT
		lh, lm := hm(left)
		col := rgba(0xffe1a0ff)
		if left < 1.5 {
			col = rgba(0xff8a5cff)
		}
		drawText(dst, fmt.Sprintf("Dawn in %dh %02dm", lh, lm), 12, y+34, 8, col, AlignLeft)
	}
	// The continents, lit where Santa's been.
	been, _ := r.Continents()
	for i := range continentCount {
		x := ScreenW - 12 - float64(continentCount-1-i)*26
		c := rgba(0x39415cff)
		if been[i] {
			c = rgba(0x3fb950ff)
		}
		drawText(dst, continentShort[i], x, y+8, 8, c, AlignRight)
	}
	drawText(dst, fmt.Sprintf("%d presents", r.Presents), ScreenW-12, y+22, 8, rgba(0xffd34dff), AlignRight)
	drawText(dst, fmt.Sprintf("%d of %d cities", len(r.Order), r.Count()), ScreenW-12, y+34, 8, rgba(0x8fa3c8ff), AlignRight)
}

// present is a little wrapped box: c the paper, r the ribbon.
func present(dst *ebiten.Image, x, y, s float64, c, r color.RGBA) {
	rect(dst, x-s, y-s, 2*s, 2*s, c)
	rect(dst, x-0.5, y-s, 1, 2*s, r)
	rect(dst, x-s, y-0.5, 2*s, 1, r)
}

// drawSleighIcon is Santa on the map, small, bobbing.
func drawSleighIcon(dst *ebiten.Image, x, y float64, t int) {
	y += math.Sin(float64(t)/10) * 1.5
	rect(dst, x-5, y-2, 8, 3, rgba(0xd42a2aff))
	rect(dst, x-6, y+1, 10, 1, rgba(0xf5d76eff))
	rect(dst, x-3, y-5, 3, 3, rgba(0xd42a2aff))
	rect(dst, x-2, y-4, 2, 1, rgba(0xffffffff))
	rect(dst, x+5, y-3, 4, 2, rgba(0x8a5a2bff))
	rect(dst, x+9, y-4, 1, 1, rgba(0xff3030ff))
}
