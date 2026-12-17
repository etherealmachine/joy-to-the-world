// Joy to the World: Santa's Christmas Eve, a city at a time, ahead of the
// sunrise sweeping west round the world.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

type State int

const (
	StateTitle State = iota
	StateMap
	StateFlight
	StateResults
	StateEnd
)

// Game is the whole game: the run, the screen it's on and what that
// screen holds.
type Game struct {
	in      Input
	drawn   bool // the first frame's drawn: the page's loading bar can go
	state   State
	run     *Run
	world   *MapScreen
	flight  *Flight
	results *Results
	end     *EndScreen
	title   *TitleScreen
	frame   int

	shotPath  string
	shotFrame int
	quit      bool
	menu      *Menu // open over the game, paused, when not nil
}

var (
	flagShot     = flag.String("shot", "", "save a screenshot to this PNG and quit")
	flagFrame    = flag.Int("frame", 30, "the frame -shot is taken at")
	flagScene    = flag.String("scene", "title", "start at: title, map, city, results, end")
	flagCity     = flag.String("city", "London", "the city -scene city flies")
	flagSeed     = flag.Uint64("seed", 0, "the run's seed (0: from the clock)")
	flagHour     = flag.Float64("hour", 0, "the hour of the night -scene map starts at")
	flagAuto     = flag.Bool("auto", false, "let a bot play")
	flagSkill    = flag.Float64("skill", 0.8, "how well -auto plays, 0 to 1")
	flagMute     = flag.Bool("mute", false, "no sound")
	flagWindow   = flag.Int("scale", 3, "window size, in screen pixels a game pixel")
	flagSim      = flag.Bool("sim", false, "print simulated whole runs at a few skills and quit")
	flagWavs     = flag.String("wavs", "", "write every tune and sound to this folder as WAVs and quit")
	flagTutStep  = flag.Int("tutstep", 0, "with -scene tutorial: start at step 2 (press) or 3 (treats), for shots")
	flagEasy     = flag.Bool("easy", false, "easy mode: no torches, any button drops")
	flagMenu     = flag.Bool("menu", false, "open the pause menu at the start, for shots")
	flagPads     = flag.Int("pads", 0, "pretend this many controllers are connected, for shots")
	flagKids     = flag.Bool("kids", false, "every house a child awake")
	flagShowcase = flag.Bool("showcase", false, "every other house one of the city's own buildings, in turn")
)

func main() {
	flag.Parse()
	seed := *flagSeed
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}
	if *flagWavs != "" {
		if err := writeWavs(*flagWavs); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *flagSim {
		simulate(seed)
		return
	}
	log.Printf("seed %d", seed)
	if !*flagMute {
		initSound()
	}
	g := &Game{shotPath: *flagShot, shotFrame: *flagFrame}
	g.run = NewRun(seed)
	g.run.Easy = *flagEasy
	if *flagAuto {
		g.in.script = newBot(g, *flagSkill).step
	}
	switch *flagScene {
	case "map":
		g.run.T = *flagHour
		g.toMap()
	case "city":
		i := cityByName(*flagCity)
		if i < 0 {
			log.Fatalf("no city %q", *flagCity)
		}
		g.run.T = *flagHour
		g.toFlight(i)
	case "results":
		i := cityByName(*flagCity)
		g.flight = NewFlight(g.run, i)
		g.flight.fakeResult()
		g.run.Finish(g.flight)
		g.toResults()
	case "tutorial":
		g.toTutorial()
		if *flagTutStep == 2 {
			f := g.flight
			f.tut.stage, f.lock = tutPress, f.tut.house
			f.tut.house.Opened, f.tut.house.Shut = 0.01, math.Inf(1)
		}
		if *flagTutStep == 3 {
			g.flight.tut.house.Done = 1
			g.flight.startTreats()
			g.flight.tut.stage = tutTreats
		}
	case "end":
		g.run.fakeEnd()
		g.toEnd()
	default:
		g.toTitle()
	}
	if *flagMenu {
		g.openMenu()
	}
	loadingStep(0.95)
	ebiten.SetWindowSize(ScreenW**flagWindow, ScreenH**flagWindow)
	ebiten.SetWindowTitle("Joy to the World")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(g); err != nil && err != errQuit {
		log.Fatal(err)
	}
}

var errQuit = fmt.Errorf("quit")

func (g *Game) toTitle() {
	g.state = StateTitle
	g.title = &TitleScreen{}
	playMusic("title")
}

func (g *Game) toMap() {
	g.state = StateMap
	if g.world == nil {
		g.world = NewMapScreen(g.run)
	}
	g.world.Enter()
	playMusic("map")
}

func (g *Game) toFlight(i int) {
	g.state = StateFlight
	g.flight = NewFlight(g.run, i)
	playMusic(g.flight.tune)
}

// toTutorial flies the tutorial, then on to the map.
func (g *Game) toTutorial() {
	g.state = StateFlight
	g.flight = NewTutorial(g.run)
	playMusic(g.flight.tune)
}

func (g *Game) toResults() {
	playVoice("merry")
	g.state = StateResults
	g.results = NewResults(g.run, g.flight)
	playMusic("")
	// The next city's tune, made while the results show.
	if n := g.run.Next(); n >= 0 {
		ensureTune(flightTune(g.run, n))
	}
}

func (g *Game) toEnd() {
	g.state = StateEnd
	g.end = NewEndScreen(g.run)
	playMusic("end")
	playVoice("goodnight", "merry")
}

func (g *Game) newRun() {
	easy := g.run.Easy
	g.run = NewRun(rand.Uint64())
	g.run.Easy = easy
	g.world = nil
	g.toMap()
}

func (g *Game) Update() error {
	if g.quit {
		return errQuit
	}
	g.frame++
	g.in.roles = g.state == StateFlight
	g.in.Update()
	updateSound()
	if g.menu != nil {
		g.updateMenu()
		return nil
	}
	if g.in.Pressed(Start) && (g.state != StateTitle || g.title.stage == 0) {
		g.openMenu()
		return nil
	}
	switch g.state {
	case StateTitle:
		if g.title.Update(&g.in) {
			g.run.Easy = g.title.easy
			if g.title.tutorial {
				g.toTutorial()
			} else {
				g.toMap()
			}
		}
	case StateMap:
		if i, ok := g.world.Update(&g.in); ok {
			if i < 0 {
				g.toEnd()
			} else {
				g.toFlight(i)
			}
		}
	case StateFlight:
		if g.flight.Update(&g.in) {
			if g.flight.tut != nil {
				g.toMap()
			} else {
				g.run.Finish(g.flight)
				g.toResults()
			}
		}
	case StateResults:
		if g.results.Update(&g.in) {
			g.toMap()
		}
	case StateEnd:
		if g.end.Update(&g.in) {
			g.newRun()
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if !g.drawn {
		g.drawn = true
		defer loadingDone()
	}
	switch g.state {
	case StateTitle:
		g.title.Draw(screen)
	case StateMap:
		g.world.Draw(screen, g.in.keyboard)
	case StateFlight:
		g.flight.Draw(screen, g.in.keyboard)
	case StateResults:
		g.results.Draw(screen)
	case StateEnd:
		g.end.Draw(screen)
	}
	if g.menu != nil {
		g.menu.Draw(screen)
	}
	if g.shotPath != "" && g.frame >= g.shotFrame {
		saveShot(screen, g.shotPath)
		g.quit = true
		g.shotPath = ""
	}
}

func saveShot(screen *ebiten.Image, path string) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, screen); err != nil {
		log.Fatal(err)
	}
	log.Printf("saved %s", path)
}

func (g *Game) Layout(w, h int) (int, int) { return ScreenW, ScreenH }

// Menu is the pause menu, Escape or Start: carry on, back to the title,
// or quit.
type Menu struct {
	items []string
	sel   int
	t     float64
}

func (g *Game) openMenu() {
	items := []string{"Resume", "Back to title", "Quit"}
	if g.state == StateTitle {
		items = []string{"Resume", "Quit"}
	}
	g.menu = &Menu{items: items}
	pauseMusic(true)
	playSound("tick")
}

func (g *Game) updateMenu() {
	m := g.menu
	m.t += dt
	in := &g.in
	switch {
	case in.Pressed(Up):
		m.sel = (m.sel + len(m.items) - 1) % len(m.items)
		playSound("tick")
	case in.Pressed(Down):
		m.sel = (m.sel + 1) % len(m.items)
		playSound("tick")
	case in.Pressed(Start) || in.Pressed(BtnB):
		g.closeMenu()
	case in.Pressed(BtnA):
		switch m.items[m.sel] {
		case "Resume":
			g.closeMenu()
		case "Back to title":
			g.menu = nil
			pauseMusic(false)
			g.run = NewRun(rand.Uint64())
			g.world = nil
			g.in.twoPlayer = false
			g.toTitle()
		case "Quit":
			g.quit = true
		}
	}
}

func (g *Game) closeMenu() {
	g.menu = nil
	pauseMusic(false)
	playSound("tick")
}

func (m *Menu) Draw(dst *ebiten.Image) {
	rect(dst, 0, 0, ScreenW, ScreenH, rgba(0x05081880))
	h := 40 + 18*float64(len(m.items))
	x, y := ScreenW/2-80.0, ScreenH/2-h/2
	panel(dst, x, y, 160, h)
	drawTextShadow(dst, "PAUSED", ScreenW/2, y+12, 8, rgba(0xe5484dff), AlignCenter)
	for i, it := range m.items {
		c := rgba(0x9aa3b8ff)
		iy := y + 34 + float64(i)*18
		if i == m.sel {
			c = rgba(0xffffffff)
			drawTextShadow(dst, ">", x+22, iy, 8, rgba(0xffd34dff), AlignCenter)
		}
		drawTextShadow(dst, it, ScreenW/2, iy, 8, c, AlignCenter)
	}
}
