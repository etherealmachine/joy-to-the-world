package main

import (
	"bytes"
	"embed"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// Sound is a 16-bit console's, made here at start: flute, glockenspiel,
// harp, strings, a plucked bass, soft drums and sleigh bells, in stereo
// through an echo. The voices are macOS's say (`make voices`).

//go:embed assets/voice/*.wav
var voiceFS embed.FS

const sampleRate = 44100

var (
	actx    *audio.Context
	sfx     = map[string][]byte{}
	voices  = map[string][][]byte{} // each a take or more
	tunesMu sync.Mutex
	tunes   = map[string][]byte{}
	music   *audio.Player
	musicID string
	fadeOut *audio.Player
	// holdover is the last tune, playing on until the one asked for is
	// made, so there's no quiet while it is.
	holdover *audio.Player
	// The tune's clock: how far into it, unwrapped over its loops.
	musicLen       float64
	musicLast      float64
	musicLoops     int
	musicRequested time.Time
)

func initSound() {
	actx = audio.NewContext(sampleRate)
	loadingStep(0.1)
	loadVoices()
	loadingStep(0.4)
	makeEffects()
	loadingStep(0.5)
	// The title's tune while the page still shows its loading bar, so the
	// music's there with the title. The rest take a moment each, so off
	// the main thread, stepping aside for any the game asks for.
	makeTune("title")
	loadingStep(0.9)
	go func() {
		for _, name := range []string{"map", "flight0", "flight1", "flight2", "flight3", "end"} {
			for wanted.Load() > 0 {
				time.Sleep(50 * time.Millisecond)
			}
			makeTune(name)
		}
	}()
}

// loadVoices reads the voices, each take dressed to sit in the music.
func loadVoices() {
	entries, _ := voiceFS.ReadDir("assets/voice")
	for _, e := range entries {
		b, err := voiceFS.ReadFile("assets/voice/" + e.Name())
		if err != nil {
			log.Print(err)
			continue
		}
		// afconvert writes WAVE_FORMAT_EXTENSIBLE from a recording with a
		// channel layout; it's still plain PCM, so say so.
		if len(b) > 22 && b[20] == 0xfe && b[21] == 0xff {
			b = bytes.Clone(b)
			b[20], b[21] = 1, 0
		}
		st, err := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(b))
		if err != nil {
			log.Print(e.Name(), err)
			continue
		}
		pcm, _ := io.ReadAll(st)
		// hohoho-2.wav is another take of hohoho.
		name, _, _ := strings.Cut(strings.TrimSuffix(e.Name(), ".wav"), "-")
		voices[name] = append(voices[name], dressVoice(pcm))
	}
}

// --- Notes ---

func freq(n string) float64 {
	oct, _ := strconv.Atoi(n[len(n)-1:])
	semi := noteIndex[n[:len(n)-1]] + 12*(oct+1)
	return 440 * math.Pow(2, float64(semi-69)/12)
}

func midiFreq(m float64) float64 { return 440 * math.Pow(2, (m-69)/12) }

var noteIndex = map[string]int{"C": 0, "C#": 1, "Db": 1, "D": 2, "D#": 3, "Eb": 3, "E": 4, "F": 5, "F#": 6, "Gb": 6, "G": 7, "G#": 8, "Ab": 8, "A": 9, "A#": 10, "Bb": 10, "B": 11}

// chordTones is a chord's notes as MIDI numbers about octave 4: "C", "Am",
// "G7", "Bb", "F#m".
func chordTones(sym string) []float64 {
	root := sym[:1]
	rest := sym[1:]
	if len(rest) > 0 && (rest[0] == '#' || rest[0] == 'b') {
		root += rest[:1]
		rest = rest[1:]
	}
	r := float64(60 + noteIndex[root])
	third := 4.0
	if strings.HasPrefix(rest, "m") {
		third = 3
	}
	tones := []float64{r, r + third, r + 7}
	if strings.Contains(rest, "7") {
		tones = append(tones, r+10)
	} else {
		tones = append(tones, r+12)
	}
	return tones
}

// --- Effects ---

// fx renders secs of a sound from a voice of time.
func fx(secs float64, voice func(t float64) float64) []byte {
	n := int(secs * sampleRate)
	b := make([]byte, n*4)
	lp := 0.0
	for i := 0; i < n; i++ {
		v := voice(float64(i) / sampleRate)
		lp += (v - lp) * 0.7
		put(b, i, lp)
	}
	return b
}

func put(b []byte, i int, v float64) {
	s := int16(clamp(v, -1, 1) * 32000)
	b[i*4], b[i*4+1] = byte(s), byte(s>>8)
	b[i*4+2], b[i*4+3] = byte(s), byte(s>>8)
}

func makeEffects() {
	// Pickups: a glockenspiel's two notes for a candy cane, a harp's run
	// for cookies, a marimba's for milk.
	sfx["candy"] = notesFx(0.06, glock, 0.3, 88, 95)
	sfx["cookie"] = notesFx(0.05, glock, 0.26, 84, 88, 91, 96)
	sfx["milk"] = notesFx(0.07, marimba, 0.4, 79, 84, 88)
	// Drops, by how well timed.
	sfx["perfect"] = fx(1.0, func(t float64) float64 {
		v := 0.0
		for k, n := range []float64{84, 88, 91, 96, 100, 103} {
			v += glock(midiFreq(n), t-float64(k)*0.045) * 0.16
		}
		return v + bell(2093, t-0.25)*0.12 + jingle(t-0.05, 1)*0.5
	})
	sfx["great"] = notesFx(0.05, glock, 0.24, 84, 88, 91, 96)
	sfx["good"] = notesFx(0.06, glock, 0.24, 79, 84, 88)
	sfx["ok"] = notesFx(0.07, marimba, 0.35, 76, 79)
	sfx["chime"] = fx(0.7, func(t float64) float64 { return bell(1568, t)*0.1 + bell(2093, t-0.05)*0.07 })
	sfx["throw"] = fx(0.3, func(t float64) float64 {
		return softNoise(t, 1800+5000*t) * math.Sin(math.Pi*t/0.3) * 0.18
	})
	sfx["miss"] = notesFx(0.11, marimba, 0.4, 67, 62)
	sfx["alarm"] = fx(0.6, func(t float64) float64 {
		f := midiFreq(76)
		if int(t/0.15)%2 == 1 {
			f = midiFreq(71)
		}
		s := math.Mod(t, 0.15)
		return (math.Sin(2*math.Pi*f*t) + 0.3*math.Sin(6*math.Pi*f*t)) * math.Min(1, s*80) * math.Exp(-s*6) * 0.18 * math.Min(1, (0.6-t)*20)
	})
	sfx["tick"] = notesFx(0.02, marimba, 0.3, 91)
	sfx["go"] = fx(1.0, func(t float64) float64 {
		v := 0.0
		for k, n := range []float64{72, 76, 79, 84, 88, 91, 96} {
			v += glock(midiFreq(n), t-float64(k)*0.05) * 0.14
		}
		return v + jingle(t-0.1, 0)*0.6
	})
}

// notesFx is notes, each step seconds, on an instrument.
func notesFx(step float64, inst func(f, s float64) float64, gain float64, notes ...float64) []byte {
	return fx(step*float64(len(notes))+0.6, func(t float64) float64 {
		v := 0.0
		for k, n := range notes {
			v += inst(midiFreq(n), t-float64(k)*step)
		}
		return v * gain
	})
}

// --- Instruments: sampled-sounding, as on a 16-bit console ---

// glock is a glockenspiel struck at f, s seconds after: a little FM.
func glock(f, s float64) float64 {
	if s < 0 || s > 2 {
		return 0
	}
	m := 1.2 * math.Exp(-s*9) * math.Sin(2*math.Pi*f*3.5*s)
	return math.Sin(2*math.Pi*f*s+m) * math.Exp(-s*3.2) * math.Min(1, s*600)
}

// marimba is a soft mallet at f.
func marimba(f, s float64) float64 {
	if s < 0 || s > 1.5 {
		return 0
	}
	return (math.Sin(2*math.Pi*f*s)*math.Exp(-s*7) + 0.35*math.Sin(2*math.Pi*f*4*s)*math.Exp(-s*22)) * math.Min(1, s*500)
}

// softNoise is noise smoothed to about cutoff hertz.
func softNoise(t, cutoff float64) float64 {
	r := sampleRate / math.Max(cutoff, 50)
	i := t * sampleRate / r
	k := math.Floor(i)
	a := float64(hash2(int(k), 977)&0xffff)/32768 - 1
	b := float64(hash2(int(k)+1, 977)&0xffff)/32768 - 1
	u := i - k
	u = u * u * (3 - 2*u)
	return a + (b-a)*u
}

// bell is a struck bell at frequency n, s seconds after.
func bell(n, s float64) float64 {
	if s < 0 {
		return 0
	}
	a := math.Min(1, s*400)
	return a * (math.Sin(2*math.Pi*n*s)*math.Exp(-s*5) +
		0.4*math.Sin(2*math.Pi*n*2.76*s)*math.Exp(-s*9))
}

// jingle is a shake of sleigh bells, s seconds after, seeded by k.
func jingle(s float64, k int) float64 {
	if s < 0 {
		return 0
	}
	v := 0.0
	for i, n := range []float64{5200, 6100, 7300, 8100} {
		d := s - float64(i)*0.011 - float64(k%3)*0.004
		if d > 0 {
			v += math.Sin(2*math.Pi*n*d) * math.Exp(-d*32)
		}
	}
	return v * 0.22
}

// --- Tunes ---

// Song is a carol arranged: its melody ("E5:1 G5:.5 R:1", a note and its
// beats), a chord every chordBeats beats, a bar's beats for the drums.
type Song struct {
	Melody     string
	Chords     string
	ChordBeats float64
	Meter      int
	BPM        float64
	Drums      bool
	Bells      bool
	Gentle     bool   // softer: no echo, a slower arpeggio
	Key        string // its tonic, for a region's mode: "C", "F"
	Mode       string // the region's mode it's played in; "" for major
}

// Modes re-tune a major tune into a region's own sound: each semitone
// above the tonic moves by so many. The same melody, rhythm and chords,
// their notes bent into the mode.
var modes = map[string][12]int{
	// Phrygian, the in scale's seven-note cousin: Japan.
	"in": {0, 0, -1, 0, -1, 0, 0, 0, 0, -1, 0, -1},
	// Major pentatonic, no fourth or seventh: China, Korea, Thailand.
	"pentatonic": {0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, -2},
	// Hijaz: a flat second, the third kept, flat sixth and seventh.
	"hijaz": {0, 0, -1, 0, 0, 0, 0, 0, 0, -1, 0, -1},
	// Bhairav: flat second and sixth over a major third and seventh.
	"bhairav": {0, 0, -1, 0, 0, 0, 0, 0, 0, -1, 0, 0},
	// Mixolydian, the flattened seventh of highlife and the Andes.
	"mixolydian": {0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, -1},
	// Harmonic minor, a tango's.
	"tango": {0, 0, 0, 0, -1, 0, 0, 0, 0, -1, 0, 0},
	// Natural minor: the long northern night.
	"minor": {0, 0, 0, 0, -1, 0, 0, 0, 0, -1, 0, -1},
	// Lydian, the raised fourth, bright and drifting: bossa nova.
	"lydian": {0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0},
}

// cityMode is the mode a city's flight tune is played in.
var cityMode = map[string]string{
	"Tokyo": "in", "Seoul": "pentatonic", "Beijing": "pentatonic", "Hong Kong": "pentatonic", "Bangkok": "pentatonic",
	"Mumbai": "bhairav", "Dubai": "hijaz", "Cairo": "hijaz",
	"Lagos": "mixolydian", "Nairobi": "mixolydian",
	"Moscow": "minor", "Reykjavik": "minor",
	"Buenos Aires": "tango", "Rio de Janeiro": "lydian", "Mexico City": "mixolydian",
}

// tuneID names a song in a mode: "flight2:hijaz".
func tuneID(base, mode string) string {
	if mode == "" {
		return base
	}
	return base + ":" + mode
}

// songFor is the song a tune id names, in its mode.
func songFor(id string) Song {
	base, mode, _ := strings.Cut(id, ":")
	s := songs[base]
	s.Mode = mode
	return s
}

// bend moves a MIDI note into the song's mode.
func (s Song) bend(m float64) float64 {
	if s.Mode == "" {
		return m
	}
	rel := (int(math.Round(m)) - noteIndex[s.Key] + 120) % 12
	return m + float64(modes[s.Mode][rel])
}

var (
	rendering = map[string]bool{}
	// renderMu lets one tune render at a time. In a browser two at once
	// would take turns sleeping and never give the page its thread back:
	// the game would freeze and its sound crackle.
	renderMu sync.Mutex
	// wanted counts the tunes the game's asked for that aren't made yet,
	// which go before the ones made ahead at the start.
	wanted atomic.Int32
)

// claimTune marks a tune as being made, false if it's made or being made.
func claimTune(id string) bool {
	tunesMu.Lock()
	defer tunesMu.Unlock()
	if _, ok := tunes[id]; ok || rendering[id] || id == "" {
		return false
	}
	rendering[id] = true
	return true
}

// makeTune makes a tune here and now, unless it's made or being made.
func makeTune(id string) {
	if claimTune(id) {
		renderClaimed(id)
	}
}

func renderClaimed(id string) {
	renderMu.Lock()
	b := renderTune(songFor(id))
	renderMu.Unlock()
	tunesMu.Lock()
	tunes[id] = b
	tunesMu.Unlock()
}

// tuneReady is whether a tune's made, or there's no sound to wait for.
func tuneReady(id string) bool {
	if actx == nil {
		return true
	}
	tunesMu.Lock()
	defer tunesMu.Unlock()
	_, ok := tunes[id]
	return ok
}

// ensureTune starts making a tune, off the main thread, if it isn't made.
func ensureTune(id string) {
	if actx == nil || !claimTune(id) {
		return
	}
	wanted.Add(1)
	go func() {
		defer wanted.Add(-1)
		renderClaimed(id)
	}()
}

var songs = map[string]Song{
	"title": joyToTheWorld(112, true),
	"map": {Melody: "G4:1.5 A4:.5 G4:1 E4:3 G4:1.5 A4:.5 G4:1 E4:3 D5:2 D5:1 B4:3 C5:2 C5:1 G4:3 " +
		"A4:2 A4:1 C5:1.5 B4:.5 A4:1 G4:1.5 A4:.5 G4:1 E4:3 A4:2 A4:1 C5:1.5 B4:.5 A4:1 G4:1.5 A4:.5 G4:1 E4:3 " +
		"D5:2 D5:1 F5:1.5 D5:.5 B4:1 C5:3 E5:3 C5:1.5 G4:.5 E4:1 G4:1.5 F4:.5 D4:1 C4:6",
		Chords: "C C C C G G C C F F C C F F C C G G C C C G C C", ChordBeats: 3, Meter: 3, BPM: 96, Gentle: true},
	"flight0": {Melody: "G4:1 E5:1 D5:1 C5:1 G4:3 G4:.5 G4:.5 G4:1 E5:1 D5:1 C5:1 A4:4 " +
		"A4:1 F5:1 E5:1 D5:1 B4:4 G5:1 G5:1 F5:1 D5:1 E5:4 " +
		"G4:1 E5:1 D5:1 C5:1 G4:4 G4:1 E5:1 D5:1 C5:1 A4:3 A4:1 " +
		"A4:1 F5:1 E5:1 D5:1 G5:1 G5:1 G5:1 G5:1 A5:1 G5:1 F5:1 D5:1 C5:2 G5:2 " +
		"E5:1 E5:1 E5:2 E5:1 E5:1 E5:2 E5:1 G5:1 C5:1.5 D5:.5 E5:4 " +
		"F5:1 F5:1 F5:1.5 F5:.5 F5:1 E5:1 E5:1 E5:.5 E5:.5 E5:1 D5:1 D5:1 E5:1 D5:2 G5:2 " +
		"E5:1 E5:1 E5:2 E5:1 E5:1 E5:2 E5:1 G5:1 C5:1.5 D5:.5 E5:4 " +
		"F5:1 F5:1 F5:1.5 F5:.5 F5:1 E5:1 E5:1 E5:.5 E5:.5 G5:1 G5:1 F5:1 D5:1 C5:4",
		Chords: "C C C F Dm G G C C C C F Dm G G7 C C C C C F C D7 G C C C C F C G7 C", ChordBeats: 4, Meter: 4, BPM: 160, Drums: true, Bells: true, Key: "C"},
	"flight1": {Melody: "C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 G4:.5 A4:.5 Bb4:.5 G4:.5 A4:1.5 G4:.5 F4:1 E4:1 F4:2 " +
		"C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 G4:.5 A4:.5 Bb4:.5 G4:.5 A4:1.5 G4:.5 F4:1 E4:1 F4:2 " +
		"G4:1.5 A4:.5 Bb4:1 G4:1 A4:1.5 Bb4:.5 C5:1 G4:1 A4:.5 B4:.5 C5:1 D5:.5 E5:.5 F5:1 E5:1 D5:1 C5:2 " +
		"C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 D5:.5 D5:.5 D5:.5 D5:.5 C5:1.5 Bb4:.5 A4:1 G4:1 F4:2",
		Chords: "F F C F F F C F C F F C F F Bb C", ChordBeats: 4, Meter: 4, BPM: 150, Drums: true, Bells: true, Key: "F"},
	"flight2": weWishYou(168),
	"flight3": joyToTheWorld(136, false),
	"end":     weWishYou(140),
}

func weWishYou(bpm float64) Song {
	return Song{Melody: "R:2 D4:1 G4:1 G4:.5 A4:.5 G4:.5 F#4:.5 E4:1 E4:1 E4:1 A4:1 A4:.5 B4:.5 A4:.5 G4:.5 F#4:1 D4:1 D4:1 " +
		"B4:1 B4:.5 C5:.5 B4:.5 A4:.5 G4:1 E4:1 D4:.5 D4:.5 E4:1 A4:1 F#4:1 G4:2 D4:1 " +
		"G4:1 G4:1 G4:1 F#4:2 F#4:1 G4:1 F#4:1 E4:1 D4:2 A4:1 B4:1 A4:.5 A4:.5 G4:.5 G4:.5 D5:1 D4:1 D4:.5 D4:.5 E4:1 A4:1 F#4:1 G4:3",
		Chords: "D G C A7 D B7 Em A7 G G D A7 D G C D7 G", ChordBeats: 3, Meter: 3, BPM: bpm, Drums: true, Bells: true, Key: "G"}
}

func joyToTheWorld(bpm float64, gentle bool) Song {
	return Song{Melody: "C5:1 B4:.75 A4:.25 G4:1.5 F4:.5 E4:1 D4:1 C4:1.5 G4:.5 A4:1.5 A4:.5 B4:1.5 B4:.5 C5:1.5 C5:.5 " +
		"C5:.5 B4:.5 A4:.5 G4:.5 G4:.75 F4:.25 E4:.5 C5:.5 C5:.5 B4:.5 A4:.5 G4:.5 G4:.75 F4:.25 E4:.5 E4:.5 " +
		"E4:.5 E4:.5 E4:.5 E4:.25 F4:.25 G4:1.5 F4:.25 E4:.25 D4:.5 D4:.5 D4:.5 D4:.25 E4:.25 F4:1.5 E4:.25 D4:.25 " +
		"C4:.5 C5:1 A4:.5 G4:.75 F4:.25 E4:.5 F4:.5 E4:1 D4:1 C4:2",
		Chords: "C F G C F G C C C C C C C G G7 C C G7 C C", ChordBeats: 2, Meter: 4, BPM: bpm, Drums: !gentle, Bells: !gentle, Gentle: gentle, Key: "C"}
}

type note struct {
	at, dur, m float64 // seconds, seconds, MIDI
}

// parse is a melody's notes and the tune's length in seconds, the length
// rounded up to whole bars.
func (s Song) parse() ([]note, float64) {
	beat := 60 / s.BPM
	var out []note
	at := 0.0
	for _, tok := range strings.Fields(s.Melody) {
		p := strings.Split(tok, ":")
		d, _ := strconv.ParseFloat(p[1], 64)
		if p[0] != "R" {
			f := freq(p[0])
			out = append(out, note{at * beat, d * beat, s.bend(69 + 12*math.Log2(f/440))})
		}
		at += d
	}
	bars := math.Ceil(at/float64(s.Meter) - 1e-9)
	return out, bars * float64(s.Meter) * beat
}

// Onsets are when the melody's notes start, seconds into the tune, and
// the tune's length: a present's moment is one of these.
func (s Song) Onsets() ([]float64, float64) {
	ns, l := s.parse()
	var out []float64
	for pass := 0.0; pass < 2; pass++ {
		for _, n := range ns {
			out = append(out, pass*l+n.at)
		}
	}
	return out, 2 * l
}

// musicBuffer is how far ahead the music's fed to the sound card.
const musicBuffer = 200 * time.Millisecond

// yieldToBrowser lets the rest of the game run while a tune renders. In a
// browser there's one thread, and the page gets it back only when every
// goroutine is asleep: Gosched isn't enough, so a renderer sleeps a moment
// after every 8ms of work, and the page keeps drawing its frames.
func yieldToBrowser() {
	if runtime.GOOS != "js" {
		runtime.Gosched()
		return
	}
	if time.Since(lastYield) > 8*time.Millisecond {
		time.Sleep(time.Millisecond)
		lastYield = time.Now()
	}
}

var lastYield time.Time

// renderTune arranges and renders a song for a 16-bit console's sound:
// a flute lead (doubled the second time through by a glockenspiel), a
// harp's arpeggios over strings, a plucked bass, soft drums and sleigh
// bells, in stereo, through a ping-pong echo.
func renderTune(s Song) []byte {
	notes, once := s.parse()
	total := 2 * once
	beat := 60 / s.BPM
	n := int(total * sampleRate)
	type bus struct {
		buf       []float64
		pan, echo float64 // -1 left to 1 right; how much to the echo
		lp        float64 // one-pole lowpass, 0..1 (1 is none)
	}
	newBus := func(pan, echo, lp float64) *bus {
		defer yieldToBrowser()
		return &bus{make([]float64, n), pan, echo, lp}
	}
	lead := newBus(0, 0.35, 0.5)
	glk := newBus(0.3, 0.4, 1)
	harp := newBus(-0.35, 0.35, 0.6)
	pad := newBus(0.15, 0.3, 0.08)
	bass := newBus(0, 0.05, 0.25)
	drums := newBus(0.1, 0.12, 0.6)
	hats := newBus(0.45, 0.1, 1)
	bells := newBus(-0.3, 0.2, 1)
	add := func(b *bus, at, dur, gain float64, voice func(s, t float64) float64) {
		i0 := int(at * sampleRate)
		i1 := min(n, i0+int(dur*sampleRate))
		for i := max(0, i0); i < i1; i++ {
			b.buf[i] += gain * voice(float64(i-i0)/sampleRate, float64(i)/sampleRate)
		}
		yieldToBrowser()
	}
	// The flute: a sine with a little of its octave and twelfth, breath,
	// a soft attack, vibrato coming in on held notes.
	flute := func(f, dur float64) func(s, t float64) float64 {
		return func(s, t float64) float64 {
			env := math.Min(1, s/0.035) * (0.85 + 0.15*math.Exp(-s*6))
			if rel := dur*0.95 - s; rel < 0 {
				env *= math.Max(0, 1+rel*14)
			}
			vib := 1.0
			if s > 0.2 {
				vib += 0.005 * math.Sin(2*math.Pi*5.2*s) * math.Min(1, (s-0.2)*3)
			}
			ph := 2 * math.Pi * f * vib * s
			return (math.Sin(ph)+0.22*math.Sin(2*ph)+0.08*math.Sin(3*ph))*env + softNoise(t, 3000)*0.03*env
		}
	}
	for pass := 0.0; pass < 2; pass++ {
		for _, nt := range notes {
			f, at := midiFreq(nt.m), pass*once+nt.at
			add(lead, at, nt.dur+0.12, 0.22, flute(f, nt.dur))
			if pass == 1 {
				add(glk, at, 1.6, 0.09, func(s, _ float64) float64 { return glock(2*f, s) })
			}
		}
	}
	// The harp: Karplus-Strong plucks, arpeggiating the chord.
	pluck := func(f, dur, damp float64, seed int) func(s, t float64) float64 {
		l := int(sampleRate / f)
		ring := make([]float64, l)
		for i := range ring {
			ring[i] = float64(hash2(i, seed)&0xffff)/32768 - 1
		}
		pos, last := 0, 0.0
		return func(s, _ float64) float64 {
			v := ring[pos]
			nxt := ring[(pos+1)%l]
			ring[pos] = damp * 0.5 * (v + nxt)
			pos = (pos + 1) % l
			last += (v - last) * 0.5
			return last * math.Min(1, (dur-s)*30)
		}
	}
	chords := strings.Fields(s.Chords)
	per := int(math.Ceil(once/(s.ChordBeats*beat) - 1e-9))
	step := beat / 2
	if !s.Gentle && s.BPM < 150 {
		step = beat / 4
	}
	for ci := 0; ci < 2*per; ci++ {
		pass, k0 := ci/per, ci%per
		tones := chordTones(chords[k0%len(chords)])
		for i := range tones {
			tones[i] = s.bend(tones[i])
		}
		c0 := float64(pass)*once + float64(k0)*s.ChordBeats*beat
		cl := s.ChordBeats * beat
		arp := []int{0, 1, 2, 3, 2, 1}
		if pass == 1 {
			arp = []int{0, 2, 3, 1, 2, 3}
		}
		k := 0
		for t := c0; t < c0+cl-1e-6; t += step {
			f := midiFreq(tones[arp[k%6]])
			add(harp, t, 1.2, 0.3, pluck(f, 1.2, 0.996, ci*31+k))
			k++
		}
		// Strings: each chord tone three saws a little apart, swelling.
		for vi, m := range tones[:3] {
			for d := -1.0; d <= 1; d++ {
				f := midiFreq(m-12) * (1 + d*0.004)
				off := float64(vi) * 0.37
				add(pad, c0, cl+0.25, 0.05, func(s, _ float64) float64 {
					env := math.Min(1, s/0.25) * math.Min(1, (cl+0.25-s)/0.25)
					ph := f*s + off
					return (2*(ph-math.Floor(ph)) - 1) * env
				})
			}
		}
		// The bass, plucked, root and fifth on the beats.
		root := tones[0] - 24
		pattern := []float64{0, 7, 12, 7}
		if s.Meter == 3 {
			pattern = []float64{0, 7, 7}
		}
		k = 0
		for t := c0; t < c0+cl-1e-6; t += beat {
			f := midiFreq(root + pattern[k%len(pattern)])
			add(bass, t, beat*0.95, 0.5, func(s, _ float64) float64 {
				ph := 2 * math.Pi * f * s
				return (math.Sin(ph) + 0.35*math.Sin(2*ph)*math.Exp(-s*8)) * math.Exp(-s*2.5) * math.Min(1, s*400) * math.Min(1, (beat*0.95-s)*40)
			})
			k++
		}
	}
	// Drums, soft: a round kick, a brushed snare, a shaker.
	if s.Drums {
		kick := func(s, _ float64) float64 {
			f := 50 + 70*math.Exp(-s*25)
			return math.Sin(2*math.Pi*f*s) * math.Exp(-s*9)
		}
		snare := func(s, t float64) float64 {
			return (softNoise(t, 6000)*0.7 + math.Sin(2*math.Pi*180*s)*0.3) * math.Exp(-s*16)
		}
		shaker := func(s, t float64) float64 {
			return softNoise(t, 14000) * math.Min(1, s*200) * math.Exp(-s*45)
		}
		bar := float64(s.Meter) * beat
		for b := 0; float64(b)*bar < total-1e-6; b++ {
			b0 := float64(b) * bar
			for k := 0; k < s.Meter*2; k++ {
				add(hats, b0+float64(k)*beat/2, 0.1, 0.06+0.04*float64(k%2), shaker)
			}
			fill := b%8 == 7
			for k := 0; k < s.Meter; k++ {
				t := b0 + float64(k)*beat
				switch {
				case fill && k == s.Meter-1:
					for q := 0; q < 3; q++ {
						add(drums, t+float64(q)*beat/3, 0.2, 0.14+0.05*float64(q), snare)
					}
				case k == 0:
					add(drums, t, 0.35, 0.6, kick)
				case s.Meter == 4 && k == 2:
					add(drums, t, 0.35, 0.45, kick)
				case s.Meter == 3:
					add(drums, t, 0.2, 0.12, snare)
				default:
					add(drums, t, 0.2, 0.2, snare)
				}
			}
		}
	}
	if s.Bells {
		for t, k := beat/2, 0; t < total; t, k = t+beat, k+1 {
			add(bells, t, 0.25, 0.3, func(s, _ float64) float64 { return jingle(s, k) })
		}
	}

	// The mix: each bus filtered and panned, part of it to a ping-pong
	// echo that loops round the tune's end so the loop is seamless.
	L, R := make([]float64, n), make([]float64, n)
	sendL, sendR := make([]float64, n), make([]float64, n)
	for _, b := range []*bus{lead, glk, harp, pad, bass, drums, hats, bells} {
		gl, gr := math.Sqrt((1-b.pan)/2)*1.41, math.Sqrt((1+b.pan)/2)*1.41
		y := 0.0
		for i, v := range b.buf {
			if i%32768 == 0 {
				yieldToBrowser()
			}
			y += (v - y) * b.lp
			L[i] += y * gl
			R[i] += y * gr
			sendL[i] += y * gl * b.echo
			sendR[i] += y * gr * b.echo
		}
	}
	dl, dr := int(beat*0.75*sampleRate), int(beat*1.5*sampleRate)
	el, er := make([]float64, n), make([]float64, n)
	lpl, lpr := 0.0, 0.0
	for pass := 0; pass < 2; pass++ { // twice, so the tail wraps the loop
		for i := 0; i < n; i++ {
			if i%32768 == 0 {
				yieldToBrowser()
			}
			il, ir := (i-dl+n)%n, (i-dr+n)%n
			lpl += (el[ir]*0.4 + sendR[il] - lpl) * 0.35
			lpr += (er[il]*0.4 + sendL[ir] - lpr) * 0.35
			el[i], er[i] = lpl, lpr
		}
	}
	b := make([]byte, n*4)
	for i := 0; i < n; i++ {
		if i%32768 == 0 {
			yieldToBrowser()
		}
		l := math.Tanh((L[i]+el[i]*0.6)*0.9) * 0.85
		r := math.Tanh((R[i]+er[i]*0.6)*0.9) * 0.85
		sl, sr := int16(l*32000), int16(r*32000)
		b[i*4], b[i*4+1] = byte(sl), byte(sl>>8)
		b[i*4+2], b[i*4+3] = byte(sr), byte(sr>>8)
	}
	return b
}

// playVoice says one of the takes of any of names, at random.
func playVoice(names ...string) {
	var takes [][]byte
	for _, n := range names {
		takes = append(takes, voices[n]...)
	}
	if actx == nil || len(takes) == 0 {
		if len(names) > 0 {
			playSound(names[0])
		}
		return
	}
	p := actx.NewPlayerFromBytes(takes[rand.IntN(len(takes))])
	p.SetVolume(1)
	p.Play()
}

func playSound(name string) {
	if actx == nil {
		return
	}
	b, ok := sfx[name]
	if takes := voices[name]; len(takes) > 0 {
		b, ok = takes[rand.IntN(len(takes))], true
	}
	if !ok {
		return
	}
	p := actx.NewPlayerFromBytes(b)
	if len(voices[name]) > 0 {
		p.SetVolume(1)
	} else {
		p.SetVolume(0.7)
	}
	p.Play()
}

// playMusic loops a tune, the last fading out; "" for quiet. A tune
// still being made starts when it's ready, the last playing on till then.
func playMusic(name string) {
	if actx == nil || name == musicID {
		return
	}
	if music != nil {
		if name != "" && !tuneReady(name) && holdover == nil {
			holdover = music
		} else {
			fade(music)
		}
	}
	if name == "" && holdover != nil {
		fade(holdover)
		holdover = nil
	}
	music, musicID = nil, name
	musicLoops, musicLast = 0, 0
	musicRequested = time.Now()
	startMusic()
}

func startMusic() {
	if musicID == "" { // quiet
		return
	}
	tunesMu.Lock()
	b, ok := tunes[musicID]
	tunesMu.Unlock()
	if !ok {
		ensureTune(musicID)
		return
	}
	if len(b) < 4 {
		log.Printf("tune %q is empty", musicID)
		return
	}
	loop := audio.NewInfiniteLoop(bytes.NewReader(b), int64(len(b)))
	p, err := actx.NewPlayer(loop)
	if err != nil {
		log.Print(err)
		return
	}
	// A deep buffer: a browser's busy moment mustn't run the music dry,
	// which crackles.
	p.SetBufferSize(musicBuffer)
	musicLen = float64(len(b)) / 4 / sampleRate
	// A tune that wasn't ready starts where it would have got to, so the
	// presents' beats stay on its notes.
	late := math.Mod(time.Since(musicRequested).Seconds(), musicLen)
	if late > 0.05 {
		if err := p.SetPosition(time.Duration(late * float64(time.Second))); err != nil {
			log.Print(err)
		}
	}
	musicLast = late
	p.SetVolume(0.5)
	p.Play()
	music = p
	if holdover != nil {
		fade(holdover)
		holdover = nil
	}
}

// fade fades a tune out, any fading already gone.
func fade(p *audio.Player) {
	if fadeOut != nil {
		fadeOut.Close()
	}
	fadeOut = p
}

// musicTime is how far into the tune playing it is, in seconds, over its
// loops; false when nothing's playing.
func musicTime() (float64, bool) {
	if music == nil || musicLen == 0 {
		return 0, false
	}
	p := math.Mod(music.Position().Seconds(), musicLen)
	if p < musicLast-musicLen/2 {
		musicLoops++
	}
	musicLast = p
	return float64(musicLoops)*musicLen + p, true
}

// pauseMusic holds the tune where it is, or lets it go on.
func pauseMusic(on bool) {
	for _, p := range []*audio.Player{music, holdover} {
		if p == nil {
			continue
		}
		if on {
			p.Pause()
		} else {
			p.Play()
		}
	}
}

func updateSound() {
	if actx != nil && music == nil && musicID != "" {
		startMusic()
	}
	if fadeOut != nil {
		v := fadeOut.Volume() - 0.03
		if v <= 0 {
			fadeOut.Close()
			fadeOut = nil
		} else {
			fadeOut.SetVolume(v)
		}
	}
}

// dressVoice readies a recording: silence trimmed off its ends, levelled,
// faded in and out, and given the music's echo.
func dressVoice(pcm []byte) []byte {
	n := len(pcm) / 4
	at := func(i int) float64 { return float64(int16(uint16(pcm[i*4])|uint16(pcm[i*4+1])<<8)) / 32768 }
	peak := 0.0
	for i := 0; i < n; i++ {
		peak = math.Max(peak, math.Abs(at(i)))
	}
	if peak == 0 {
		return pcm
	}
	// Trim: from 30ms before it first gets loud to 150ms after it last is.
	i0, i1 := 0, n
	for i0 < n && math.Abs(at(i0)) < peak*0.06 {
		i0++
	}
	for i1 > i0 && math.Abs(at(i1-1)) < peak*0.06 {
		i1--
	}
	i0 = max(0, i0-sampleRate*30/1000)
	i1 = min(n, i1+sampleRate*150/1000)
	dry := make([]float64, i1-i0)
	for i := range dry {
		dry[i] = at(i0+i) * 0.9 / peak
	}
	fade := sampleRate * 8 / 1000
	for i := 0; i < fade && i < len(dry); i++ {
		dry[i] *= float64(i) / float64(fade)
		dry[len(dry)-1-i] *= float64(i) / float64(fade)
	}
	// Two taps of echo, the second further and to the other side.
	d1, d2 := sampleRate*170/1000, sampleRate*340/1000
	v := func(k int) float64 {
		if k < 0 || k >= len(dry) {
			return 0
		}
		return dry[k]
	}
	out := make([]byte, (len(dry)+d2+sampleRate/4)*4)
	for i := 0; i < len(out)/4; i++ {
		l := v(i) + 0.22*v(i-d1) + 0.08*v(i-d2)
		r := v(i) + 0.12*v(i-d1) + 0.18*v(i-d2)
		sl, sr := int16(clamp(l, -1, 1)*32000), int16(clamp(r, -1, 1)*32000)
		out[i*4], out[i*4+1] = byte(sl), byte(sl>>8)
		out[i*4+2], out[i*4+3] = byte(sr), byte(sr>>8)
	}
	return out
}

// writeWavs writes every tune and sound to dir, to listen to.
func writeWavs(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	actx = nil
	loadVoices()
	makeEffects()
	out := map[string][]byte{}
	for k, v := range sfx {
		out["sfx-"+k] = v
	}
	for k, takes := range voices {
		for i, v := range takes {
			out[fmt.Sprintf("voice-%s-%d", k, i+1)] = v
		}
	}
	ids := []string{}
	for name := range songs {
		ids = append(ids, name)
	}
	for mode := range modes {
		ids = append(ids, tuneID("flight0", mode))
	}
	for _, name := range ids {
		s := songFor(name)
		name = strings.ReplaceAll(name, ":", "-")
		t := time.Now()
		out["tune-"+name] = renderTune(s)
		peak, sum := 0.0, 0.0
		b := out["tune-"+name]
		for i := 0; i < len(b); i += 4 {
			v := math.Abs(float64(int16(uint16(b[i])|uint16(b[i+1])<<8)) / 32768)
			peak = math.Max(peak, v)
			sum += v * v
		}
		fmt.Printf("%-8s %5.1fs  rendered in %v  peak %.2f rms %.2f\n", name, float64(len(b))/4/sampleRate, time.Since(t).Round(time.Millisecond), peak, math.Sqrt(sum/float64(len(b)/4)))
	}
	for name, b := range out {
		var w bytes.Buffer
		hdr := []any{[]byte("RIFF"), uint32(36 + len(b)), []byte("WAVEfmt "), uint32(16), uint16(1), uint16(2), uint32(sampleRate), uint32(sampleRate * 4), uint16(4), uint16(16), []byte("data"), uint32(len(b))}
		for _, v := range hdr {
			binary.Write(&w, binary.LittleEndian, v)
		}
		w.Write(b)
		if err := os.WriteFile(filepath.Join(dir, name+".wav"), w.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}
