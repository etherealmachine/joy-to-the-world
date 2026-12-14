package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The tutorial, for the smallest players: a quiet snowy street that
// doesn't scroll. First a column of light in the middle to fly into and a
// button to press, no hurry; then a child at that window, treats all
// round, and the torch to keep out of; then away to start the night.

type tutStage int

const (
	tutFly     tutStage = iota // fly into the light
	tutPress                   // locked on: press the button, no hurry
	tutDropped                 // the present on its way
	tutTreats                  // treats round a child awake
	tutAway                    // off we go
)

type Tutorial struct {
	stage tutStage
	at    float64 // f.t as the stage began
	house *House  // the house in the middle
}

// NewTutorial is a flight that's the tutorial: the houses of Reykjavik's
// generated street laid in a row, its middle one the one to drop to.
func NewTutorial(r *Run) *Flight {
	f := NewFlight(r, cityByName("Reykjavik"))
	f.tut = &Tutorial{}
	var row []House
	x := -10.0
	for _, h := range f.houses {
		if h.Special != 0 || x > ScreenW+20 {
			continue
		}
		h.X, h.Target, h.Done, h.spr = x, NoTarget, 0, nil
		x += h.W
		row = append(row, h)
	}
	f.houses = row
	for i := range f.houses {
		h := &f.houses[i]
		if h.X <= ScreenW/2 && h.X+h.W > ScreenW/2 {
			h.Target, h.Button = Nice, faceButtons[0]
			h.TX, h.TY = h.X+h.W/2, h.Top+12
			h.Beat = math.Inf(1)
			f.tut.house = h
		}
	}
	f.goodies = nil
	return f
}

// lockReach is how near a column the sleigh locks on: wider for the
// tutorial's small players.
func (f *Flight) lockReach() float64 {
	if f.tut != nil {
		return 20
	}
	return 10
}

// tutUpdate moves the tutorial on; true when Santa's flown off.
func (f *Flight) tutUpdate() bool {
	t, h := f.tut, f.tut.house
	next := func(s tutStage) { t.stage, t.at = s, f.t }
	switch t.stage {
	case tutFly:
		if f.lock != nil {
			next(tutPress)
		}
	case tutPress:
		if h.Done > 0 {
			next(tutDropped)
		}
	case tutDropped:
		if len(f.falling) == 0 && f.t-t.at > 1.2 {
			f.startTreats()
			next(tutTreats)
		}
	case tutTreats:
		// Caught: the torch can catch Santa again after a moment.
		if h.Hit && f.t-h.hitAt > 2 {
			h.Hit = false
		}
		all := true
		for _, g := range f.goodies {
			all = all && g.Got
		}
		if all {
			playVoice("hohoho")
			next(tutAway)
		}
	case tutAway:
		f.sx += (40 + 220*math.Min(1, f.t-t.at)) * dt
		f.sy += (60 - f.sy) * 0.03
		return f.sx > ScreenW+60
	}
	return false
}

// startTreats puts a child at the middle window, waking a moment from
// now, and treats all round, one high over the child's own window.
func (f *Flight) startTreats() {
	h := f.tut.house
	h.Target, h.TY = Naughty, h.Top+19
	h.NoTorch = f.run.Easy
	h.Off, h.Warn, h.On = 2.2, 0.9, 1.8
	cycle := h.Off + h.Warn + h.On
	h.Phase = cycle - math.Mod(f.t, cycle) // asleep, now
	cx := h.TX
	for _, g := range []Goodie{
		{X: cx - 160, Y: 100, Kind: Candy}, {X: cx - 130, Y: 92, Kind: Candy},
		{X: cx - 90, Y: 155, Kind: Milk}, {X: cx + 90, Y: 155, Kind: Cookie},
		{X: cx + 130, Y: 92, Kind: Candy}, {X: cx + 160, Y: 100, Kind: Candy},
		{X: cx, Y: 96, Kind: Cookie},
	} {
		f.goodies = append(f.goodies, g)
	}
}

// drawTutorial says what to do, big, with an arrow to it.
func (f *Flight) drawTutorial(dst *ebiten.Image, keyboard bool) {
	t, h := f.tut, f.tut.house
	say := func(line string, y float64, c uint32) {
		drawTextShadow(dst, line, ScreenW/2, y, 16, rgba(c), AlignCenter)
	}
	bob := math.Sin(f.t*6) * 3
	arrow := func(x, y float64) {
		poly(dst, rgba(0xffd34dff), x-7, y-8+bob, x+7, y-8+bob, x, y+bob)
		rect(dst, x-2, y-18+bob, 4, 10, rgba(0xffd34dff))
	}
	switch t.stage {
	case tutFly:
		if f.t > 1.2 {
			say("Fly to the house", 40, 0xffffffff)
			arrow(h.TX-f.cam, 140)
		}
	case tutPress:
		// "Press" and the button, strobing.
		drawTextShadow(dst, "Press", ScreenW/2-16, 40, 16, rgba(0xffffffff), AlignCenter)
		_, c := glyph(h.Button, keyboard)
		gx, gy := ScreenW/2+50.0, 47.0
		if int(f.t*8)%2 == 0 {
			circle(dst, gx, gy, 17, alpha(rgba(c), 0.45))
			circle(dst, gx, gy, 14, alpha(rgba(0xffffffff), 0.5))
		}
		drawGlyph(dst, h.Button, keyboard, gx, gy, 11+2*math.Abs(math.Sin(f.t*8)), 1)
	case tutTreats:
		say("Grab all the treats!", 30, 0xffffffff)
		if !h.NoTorch {
			say("Stay out of the light!", 50, 0xffd34dff)
		}
	case tutAway:
		say("Ho ho ho!", 30, 0xffffffff)
		say("Off we go!", 50, 0x7ee787ff)
	}
}
