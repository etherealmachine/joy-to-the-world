package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Action is what the player does, from the pad or the keys. Nothing else
// in the game asks about a key or a button.
type Action int

const (
	Up Action = iota
	Down
	Left
	Right
	BtnA // bottom face button: confirm
	BtnB // right: back
	BtnX // left
	BtnY // top
	Start
	actionCount
)

// The face buttons in the pad's diamond, and the keys in the same diamond
// under the right hand: I above, J left, L right, K below.
var keys = [actionCount][]ebiten.Key{
	Up:    {ebiten.KeyW, ebiten.KeyArrowUp},
	Down:  {ebiten.KeyS, ebiten.KeyArrowDown},
	Left:  {ebiten.KeyA, ebiten.KeyArrowLeft},
	Right: {ebiten.KeyD, ebiten.KeyArrowRight},
	BtnA:  {ebiten.KeyK, ebiten.KeySpace, ebiten.KeyEnter},
	BtnB:  {ebiten.KeyL, ebiten.KeyBackspace},
	BtnX:  {ebiten.KeyJ},
	BtnY:  {ebiten.KeyI},
	Start: {ebiten.KeyEscape, ebiten.KeyP},
}

var buttons = [actionCount][]ebiten.StandardGamepadButton{
	Up:    {ebiten.StandardGamepadButtonLeftTop},
	Down:  {ebiten.StandardGamepadButtonLeftBottom},
	Left:  {ebiten.StandardGamepadButtonLeftLeft},
	Right: {ebiten.StandardGamepadButtonLeftRight},
	BtnA:  {ebiten.StandardGamepadButtonRightBottom},
	BtnB:  {ebiten.StandardGamepadButtonRightRight},
	BtnX:  {ebiten.StandardGamepadButtonRightLeft},
	BtnY:  {ebiten.StandardGamepadButtonRightTop},
	Start: {ebiten.StandardGamepadButtonCenterRight},
}

// Input is the state of the actions this tick.
type Input struct {
	held, prev [actionCount]bool
	stickX     float64 // the stick or the keys, -1 to 1
	stickY     float64
	keyboard   bool // the keys were used last: show key letters, not buttons
	// script, when set, plays the game instead of the player (-auto).
	script func(in *Input)

	// Two players: Santa's controller steers, the elf's drops presents,
	// while roles is on (in a flight). Elsewhere both do everything.
	twoPlayer  bool
	santa, elf ebiten.GamepadID
	roles      bool
	pads       int              // standard controllers connected
	pressedA   ebiten.GamepadID // the controller A was just pressed on, or -1
}

// steering is whether an action is Santa's in two-player: the stick and
// the d-pad, and pausing.
func steering(a Action) bool { return a <= Right || a == Start }

const deadzone = 0.25

func (in *Input) Update() {
	in.prev = in.held
	in.held = [actionCount]bool{}
	in.stickX, in.stickY = 0, 0
	in.pressedA = -1
	if in.script != nil {
		in.script(in)
		return
	}
	for a := Action(0); a < actionCount; a++ {
		for _, k := range keys[a] {
			if ebiten.IsKeyPressed(k) {
				in.held[a] = true
				in.keyboard = true
			}
		}
	}
	var ids []ebiten.GamepadID
	ids = ebiten.AppendGamepadIDs(ids)
	in.pads = 0
	in.pressedA = -1
	haveSanta, haveElf := false, false
	for _, id := range ids {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			in.pads++
			haveSanta = haveSanta || id == in.santa
			haveElf = haveElf || id == in.elf
		}
	}
	if *flagPads > 0 {
		in.pads = *flagPads
	}
	// With a controller gone, both do everything again.
	locked := in.twoPlayer && in.roles && haveSanta && haveElf
	for _, id := range ids {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom) {
			in.pressedA = id
		}
		if locked && id != in.santa && id != in.elf {
			continue
		}
		for a := Action(0); a < actionCount; a++ {
			if locked && (id == in.santa) != steering(a) && a != Start {
				continue
			}
			for _, b := range buttons[a] {
				if ebiten.IsStandardGamepadButtonPressed(id, b) {
					in.held[a] = true
					in.keyboard = false
				}
			}
		}
		if locked && id != in.santa {
			continue
		}
		x := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		if math.Hypot(x, y) > deadzone {
			in.stickX, in.stickY = x, y
			in.keyboard = false
		}
	}

	if in.held[Left] {
		in.stickX = -1
	}
	if in.held[Right] {
		in.stickX = 1
	}
	if in.held[Up] {
		in.stickY = -1
	}
	if in.held[Down] {
		in.stickY = 1
	}
}

func (in *Input) Held(a Action) bool    { return in.held[a] }
func (in *Input) Pressed(a Action) bool { return in.held[a] && !in.prev[a] }

// Stick is where the left stick, the d-pad or the keys point, each axis -1 to 1.
func (in *Input) Stick() (float64, float64) { return in.stickX, in.stickY }

// Set holds an action, for a script.
func (in *Input) Set(a Action, on bool) { in.held[a] = on }

// SetStick points the stick, for a script.
func (in *Input) SetStick(x, y float64) { in.stickX, in.stickY = x, y }

// faceButtons are the four a present is dropped with.
var faceButtons = [4]Action{BtnA, BtnB, BtnX, BtnY}

// glyph is how a face button looks: its colour, and its letter on the pad
// or its key.
func glyph(a Action, keyboard bool) (string, uint32) {
	switch a {
	case BtnA:
		if keyboard {
			return "K", 0x3fb950ff
		}
		return "A", 0x3fb950ff
	case BtnB:
		if keyboard {
			return "L", 0xe5484dff
		}
		return "B", 0xe5484dff
	case BtnX:
		if keyboard {
			return "J", 0x3d8bfdff
		}
		return "X", 0x3d8bfdff
	case BtnY:
		if keyboard {
			return "I", 0xf5c518ff
		}
		return "Y", 0xf5c518ff
	}
	return "?", 0xffffffff
}

// drawGlyph draws a face button, centred at (x, y), radius r.
func drawGlyph(dst *ebiten.Image, a Action, keyboard bool, x, y, r float64, fade float64) {
	s, c := glyph(a, keyboard)
	col := alpha(rgba(c), fade)
	circle(dst, x, y+1, r, alpha(rgba(0x000000ff), 0.5*fade))
	circle(dst, x, y, r, col)
	circle(dst, x, y, r-1.5, alpha(mix(rgba(c), rgba(0x000000ff), 0.35), fade))
	drawText(dst, s, x+0.5, y-3.5, 8, alpha(rgba(0xffffffff), fade), AlignCenter)
}
