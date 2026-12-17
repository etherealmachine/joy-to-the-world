package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// Bot plays: for -auto, to watch the game play itself, and -sim, to see
// how a night goes at a skill without drawing it.
type Bot struct {
	g     *Game
	skill float64
	rng   *rand.Rand
	tick  int
	aimed map[*House]float64 // where off the column's middle it means to press
	wrong map[*House]bool
}

func newBot(g *Game, skill float64) *Bot {
	return &Bot{g: g, skill: skill, rng: rand.New(rand.NewPCG(7, uint64(skill*1000))), aimed: map[*House]float64{}, wrong: map[*House]bool{}}
}

func (b *Bot) step(in *Input) {
	b.tick++
	switch b.g.state {
	case StateFlight:
		b.fly(in, b.g.flight)
	case StateTitle, StateMap, StateResults:
		in.Set(BtnA, b.tick%20 == 0)
	case StateEnd:
		in.Set(BtnA, b.tick%20 == 0)
	}
}

// fly steers: back out of a torch's way, up or down for a goodie, and the
// button as a column passes.
func (b *Bot) fly(in *Input, f *Flight) {
	tx, ty := 140.0, f.sy
	// The goodie nearest ahead.
	best := math.Inf(1)
	for _, g := range f.goodies {
		gx := g.X - f.cam
		if g.Got || gx < f.sx-10 || gx > f.sx+160 {
			continue
		}
		if d := gx - f.sx; d < best && b.rng.Float64() < 0.2+b.skill {
			best, ty = d, g.Y
		}
	}
	for i := range f.houses {
		h := &f.houses[i]
		x := h.TX - f.cam
		if h.Target == Naughty && !h.Hit && x > f.sx-30 && x < f.sx+60 && h.lamp(f.t) != 0 {
			if b.rng.Float64() < 0.4+b.skill*0.6 {
				tx = f.sx - 60
			}
		}
		if h.Target != Nice || h.Done != 0 {
			continue
		}
		if _, ok := b.aimed[h]; !ok {
			// When it'll press, off the beat; and whether the wrong button.
			b.aimed[h] = (b.rng.Float64()*2 - 1) * 0.22 * (1.2 - b.skill)
			b.wrong[h] = b.rng.Float64() > 0.6+0.4*b.skill
		}
		// Be under the column when its beat comes.
		if wait := h.Beat - f.songT; wait < dropWindow+0.6 && wait > -dropLate && tx == 140 {
			colAt := h.TX - (f.cam + wait*scrollSpeed)
			tx = colAt + 6 + (b.rng.Float64()-0.5)*12*(1-b.skill)
		}
		if f.songT >= h.Beat+b.aimed[h] && f.songT < h.Beat+dropLate {
			btn := h.Button
			if b.wrong[h] {
				btn = faceButtons[(int(h.Button)-int(BtnA)+1)%4]
			}
			in.Set(btn, true)
		}
	}
	sx, sy := 0.0, 0.0
	if d := tx - f.sx; math.Abs(d) > 4 {
		sx = math.Copysign(1, d)
	}
	if d := ty - f.sy; math.Abs(d) > 3 {
		sy = math.Copysign(1, d)
	}
	in.SetStick(sx, sy)
}

// simulate plays whole nights at a few skills, without drawing, and
// prints how they went.
func simulate(seed uint64) {
	for _, skill := range []float64{0, 0.25, 0.5, 0.75, 1} {
		for k := uint64(0); k < 3; k++ {
			g := &Game{}
			g.run = NewRun(seed + k)
			bot := newBot(g, skill)
			g.in.script = bot.step
			m := NewMapScreen(g.run)
			m.Enter()
			for !g.run.Over() {
				i := m.urgent()
				g.state = StateFlight
				g.flight = NewFlight(g.run, i)
				for {
					g.in.Update()
					if g.flight.Update(&g.in) {
						break
					}
				}
				g.run.Finish(g.flight)
			}
			r := g.run
			_, n := r.Continents()
			fmt.Printf("skill %.2f  cities %2d  continents %d  presents %3d/%3d  perfect %3d  naughty %2d  score %6d  missed %v\n",
				skill, len(r.Order), n, r.Presents, r.Houses, r.Perfect, r.Naughty, r.Score, missed(r))
		}
	}
}

func missed(r *Run) []string {
	var out []string
	for i, c := range cities {
		if r.In[i] && r.Done[i] == nil {
			out = append(out, c.Name)
		}
	}
	return out
}
