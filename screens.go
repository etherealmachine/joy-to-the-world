package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type TitleScreen struct {
	t        float64
	flakes   []Flake
	pads     int  // controllers connected, as last seen
	two      bool // 2 players picked
	easy     bool // easy mode picked: no torches, any button drops
	row      int  // the menu row the cursor's on
	tutorial bool // HOW TO PLAY picked: the tutorial before the night
	stage    int  // 2 players: 0 choosing, 1 waiting on Santa's A, 2 the elf's
	santa    ebiten.GamepadID
}

// rows are the title menu's: players only with two controllers.
func (s *TitleScreen) rows() []string {
	if s.pads >= 2 {
		return []string{"start", "tutorial", "players", "mode"}
	}
	return []string{"start", "tutorial", "mode"}
}

// Update runs the title: with two controllers, a choice of one player or
// two, and for two, each says which controller is theirs.
func (s *TitleScreen) Update(in *Input) bool {
	s.t += dt
	s.pads = in.pads
	if s.t < 0.5 {
		return false
	}
	switch s.stage {
	case 1, 2:
		if in.Pressed(BtnB) || in.pads < 2 {
			s.stage = 0
			playSound("tick")
			return false
		}
		if in.pressedA < 0 {
			return false
		}
		if s.stage == 1 {
			s.santa = in.pressedA
			s.stage = 2
			playSound("tick")
			return false
		}
		if in.pressedA == s.santa {
			return false
		}
		in.twoPlayer, in.santa, in.elf = true, s.santa, in.pressedA
		return true
	}
	rows := s.rows()
	s.row = min(s.row, len(rows)-1)
	switch {
	case in.Pressed(Up):
		s.row = (s.row + len(rows) - 1) % len(rows)
		playSound("tick")
	case in.Pressed(Down):
		s.row = (s.row + 1) % len(rows)
		playSound("tick")
	case rows[s.row] != "start" && rows[s.row] != "tutorial" && (in.Pressed(Left) || in.Pressed(Right) || in.Pressed(BtnA)):
		if rows[s.row] == "players" {
			s.two = !s.two
		} else {
			s.easy = !s.easy
		}
		playSound("tick")
	case in.Pressed(BtnA):
		s.tutorial = rows[s.row] == "tutorial"
		if s.two && s.pads >= 2 {
			s.stage = 1
			playSound("tick")
			return false
		}
		in.twoPlayer = false
		return true
	}
	return false
}

func (s *TitleScreen) Draw(dst *ebiten.Image) {
	gradient(dst, 0, 0, ScreenW, ScreenH, rgba(0x050a24ff), rgba(0x24346aff))
	for i := 0; i < 80; i++ {
		x := math.Mod(float64(i)*97.3, ScreenW)
		y := math.Mod(float64(i)*53.1, 180)
		a := 0.4 + 0.6*math.Abs(math.Sin(s.t*1.1+float64(i)))
		rect(dst, x, y, 1, 1, alpha(rgba(0xffffffff), a))
	}
	circle(dst, 392, 120, 34, rgba(0xfff8dc28))
	circle(dst, 392, 120, 30, rgba(0xfff8dcff))
	// Santa crossing the moon.
	x := math.Mod(s.t*50, ScreenW+200) - 100
	y := 96 + math.Sin(s.t*1.5)*8
	f := &Flight{sx: x, sy: y, t: s.t}
	f.drawSleigh(dst)
	// A town asleep.
	for i := 0.0; i < 12; i++ {
		w := 40.0
		h := 30 + math.Mod(i*37, 30)
		rect(dst, i*w, ScreenH-h, w-2, h, rgba(0x0b1226ff))
		poly(dst, rgba(0x0b1226ff), i*w-2, ScreenH-h, i*w+w/2-1, ScreenH-h-12, i*w+w, ScreenH-h)
		if int(i)%3 != 1 {
			rect(dst, i*w+14, ScreenH-h+10, 5, 6, rgba(0xffd98aff))
		}
	}
	drawTextShadow(dst, "JOY TO THE WORLD", ScreenW/2, 34, 16, rgba(0xe5484dff), AlignCenter)
	drawTextShadow(dst, "Christmas Eve, around the world", ScreenW/2, 58, 8, rgba(0xbcd3ffff), AlignCenter)
	blink := int(s.t*2)%2 == 0
	switch {
	case s.stage == 1:
		drawTextShadow(dst, "2 PLAYERS", ScreenW/2, 172, 8, rgba(0xffd34dff), AlignCenter)
		if blink {
			drawTextShadow(dst, "Santa: press A on your controller", ScreenW/2, 190, 8, rgba(0xffffffff), AlignCenter)
		}
		drawTextShadow(dst, "Santa steers, the elf drops presents", ScreenW/2, 206, 8, rgba(0x9aa3b8ff), AlignCenter)
	case s.stage == 2:
		drawTextShadow(dst, "2 PLAYERS", ScreenW/2, 172, 8, rgba(0xffd34dff), AlignCenter)
		if blink {
			drawTextShadow(dst, "Elf: press A on the other one", ScreenW/2, 190, 8, rgba(0x7ee787ff), AlignCenter)
		}
		drawTextShadow(dst, "Santa's ready. B to go back", ScreenW/2, 206, 8, rgba(0x9aa3b8ff), AlignCenter)
	default:
		for i, r := range s.rows() {
			label := "START"
			switch r {
			case "tutorial":
				label = "HOW TO PLAY"
			case "players":
				label = "< 1 PLAYER >"
				if s.two {
					label = "< 2 PLAYERS >"
				}
			case "mode":
				label = "< NORMAL >"
				if s.easy {
					label = "< EASY: NO TORCHES >"
				}
			}
			y := 170 + float64(i)*15
			c := rgba(0x9aa3b8ff)
			if i == s.row {
				c = rgba(0xffffffff)
				if (r == "start" || r == "tutorial") && !blink {
					c = rgba(0xffd34dff)
				}
				drawTextShadow(dst, ">", ScreenW/2-96, y, 8, rgba(0xffd34dff), AlignCenter)
			}
			drawTextShadow(dst, label, ScreenW/2, y, 8, c, AlignCenter)
		}
	}
}

// Results is a city's tally after it's flown.
type Results struct {
	run  *Run
	city int
	res  *CityResult
	t    float64
}

func NewResults(r *Run, f *Flight) *Results {
	return &Results{run: r, city: f.city, res: r.Done[f.city]}
}

func (s *Results) Update(in *Input) bool {
	s.t += dt
	return s.t > 1.0 && (in.Pressed(BtnA) || s.t > 12)
}

func (s *Results) Draw(dst *ebiten.Image) {
	gradient(dst, 0, 0, ScreenW, ScreenH, rgba(0x070b24ff), rgba(0x1a2450ff))
	c := cities[s.city]
	r := s.res
	drawTextShadow(dst, c.Name, ScreenW/2, 22, 16, rgba(0xffffffff), AlignCenter)
	drawText(dst, "Delivered!", ScreenW/2, 44, 8, rgba(0x7ee787ff), AlignCenter)
	panel(dst, 90, 62, 300, 150)
	rows := []struct {
		label, value string
		col          uint32
	}{
		{"Presents", fmt.Sprintf("%d / %d", r.Presents, r.Houses), 0xffffffff},
		{"Perfect drops", fmt.Sprintf("%d", r.Perfect), 0xffd34dff},
		{"Candy canes", fmt.Sprintf("%d", r.Candy), 0xff8a8aff},
		{"Cookies and milk", fmt.Sprintf("%d", (r.Cookies+r.Milk)/5), 0xe8c890ff},
		{"Naughty list", fmt.Sprintf("%d", r.Naughty), 0xff5a5aff},
	}
	for i, row := range rows {
		if s.t < 0.15*float64(i+1) {
			break
		}
		y := 74 + float64(i)*16
		drawText(dst, row.label, 104, y, 8, rgba(0x8fa3c8ff), AlignLeft)
		drawText(dst, row.value, 376, y, 8, rgba(row.col), AlignRight)
	}
	if s.t > 0.9 {
		h, m := hm(r.Hours)
		drawText(dst, "Score", 104, 162, 8, rgba(0x8fa3c8ff), AlignLeft)
		drawText(dst, fmt.Sprintf("%d", r.Score), 376, 162, 8, rgba(0xffd34dff), AlignRight)
		drawText(dst, "Night it took", 104, 180, 8, rgba(0x8fa3c8ff), AlignLeft)
		drawText(dst, fmt.Sprintf("%dh %02dm", h, m), 376, 180, 8, rgba(0xbcd3ffff), AlignRight)
		bar := 0.0
		bar = (slowestHours - r.Hours) / (slowestHours - quickestHours)
		rect(dst, 104, 194, 272, 4, rgba(0x2a3358ff))
		rect(dst, 104, 194, 272*bar, 4, mix(rgba(0xff8a5cff), rgba(0x7ee787ff), bar))
	}
	if s.t > 1.0 && int(s.t*2)%2 == 0 {
		drawText(dst, "A or Space: onward", ScreenW/2, 236, 8, rgba(0xffffffff), AlignCenter)
	}
}

// EndScreen is the morning: how the night went.
type EndScreen struct {
	run *Run
	t   float64
}

func NewEndScreen(r *Run) *EndScreen { return &EndScreen{run: r} }

func (s *EndScreen) Update(in *Input) bool {
	s.t += dt
	return s.t > 2 && in.Pressed(BtnA)
}

func (s *EndScreen) Draw(dst *ebiten.Image) {
	r := s.run
	// The sky going to morning.
	a := clamp(s.t/4, 0, 1)
	gradient(dst, 0, 0, ScreenW, ScreenH, mix(rgba(0x0a1030ff), rgba(0x3a6ab0ff), a), mix(rgba(0x2a3060ff), rgba(0xffb070ff), a))
	title, col := "The dawn caught up", rgba(0xffd0a0ff)
	if r.AroundTheWorld() {
		title, col = "Around the world!", rgba(0x7ee787ff)
	}
	drawTextShadow(dst, title, ScreenW/2, 24, 16, col, AlignCenter)
	panel(dst, 80, 54, 320, 160)
	been, n := r.Continents()
	for i := range continentCount {
		x := 120 + float64(i)*48
		c := rgba(0x39415cff)
		if been[i] {
			c = rgba(0x3fb950ff)
		}
		drawText(dst, continentShort[i], x, 66, 8, c, AlignCenter)
	}
	rows := [][2]string{
		{"Cities", fmt.Sprintf("%d / %d", len(r.Order), len(cities))},
		{"Continents", fmt.Sprintf("%d / %d", n, continentCount)},
		{"Presents", fmt.Sprintf("%d / %d", r.Presents, r.Houses)},
		{"Perfect drops", fmt.Sprintf("%d", r.Perfect)},
		{"Naughty list", fmt.Sprintf("%d", r.Naughty)},
	}
	for i, row := range rows {
		y := 86 + float64(i)*16
		drawText(dst, row[0], 96, y, 8, rgba(0x8fa3c8ff), AlignLeft)
		drawText(dst, row[1], 384, y, 8, rgba(0xffffffff), AlignRight)
	}
	drawText(dst, "SCORE", 96, 178, 8, rgba(0x8fa3c8ff), AlignLeft)
	drawText(dst, fmt.Sprintf("%d", r.Score), 384, 174, 16, rgba(0xffd34dff), AlignRight)
	drawTextShadow(dst, "Merry Christmas!", ScreenW/2, 226, 8, rgba(0xffffffff), AlignCenter)
	if s.t > 2 && int(s.t*2)%2 == 0 {
		drawText(dst, "A or Space: another night", ScreenW/2, 248, 8, rgba(0xffffffff), AlignCenter)
	}
}
