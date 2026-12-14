// Joy to the World: Santa's Christmas Eve, a city at a time, ahead of the
// sunrise sweeping west round the world.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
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
	case "end":
		g.run.fakeEnd()
		g.toEnd()
	default:
		g.toTitle()
	}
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

func (g *Game) toResults() {
	playVoice("merry")
	g.state = StateResults
	g.results = NewResults(g.run, g.flight)
	playMusic("")
}

func (g *Game) toEnd() {
	g.state = StateEnd
	g.end = NewEndScreen(g.run)
	playMusic("end")
	playVoice("goodnight", "merry")
}

func (g *Game) newRun() {
	g.run = NewRun(rand.Uint64())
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
	switch g.state {
	case StateTitle:
		if g.title.Update(&g.in) {
			g.toMap()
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
			g.run.Finish(g.flight)
			g.toResults()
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
