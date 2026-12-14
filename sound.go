package main

import (
	"bytes"
	"embed"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// Sound is chiptune, made here at start: pulse waves for the tune and its
// echo and arpeggios, a stepped triangle for the bass, noise for the
// drums, and sleigh bells. The voices are macOS's say (`make voices`).

//go:embed assets/voice/*.wav
var voiceFS embed.FS

const sampleRate = 44100

var (
	actx    *audio.Context
	sfx     = map[string][]byte{}
	tunesMu sync.Mutex
	tunes   = map[string][]byte{}
	music   *audio.Player
	musicID string
	fadeOut *audio.Player
	// The tune's clock: how far into it, unwrapped over its loops.
	musicLen       float64
	musicLast      float64
	musicLoops     int
	musicRequested time.Time
)

func initSound() {
	actx = audio.NewContext(sampleRate)
	for _, name := range []string{"hohoho", "naughty", "merry", "nice"} {
		b, err := voiceFS.ReadFile("assets/voice/" + name + ".wav")
		if err != nil {
			log.Print(err)
			continue
		}
		s, err := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(b))
		if err != nil {
			log.Print(err)
			continue
		}
		pcm, _ := io.ReadAll(s)
		sfx[name] = pcm
	}
	makeEffects()
	// The tunes take a moment each: the one wanted first, then the rest,
	// off the main thread.
	go func() {
		for _, name := range []string{"title", "map", "flight0", "flight1", "flight2", "flight3", "end"} {
			b := renderTune(songs[name])
			tunesMu.Lock()
			tunes[name] = b
			tunesMu.Unlock()
		}
	}()
}

// --- Oscillators ---

// pulse is a square wave of duty d at phase ph (cycles).
func pulse(ph, d float64) float64 {
	if ph-math.Floor(ph) < d {
		return 1
	}
	return -1
}

// tri is the NES's triangle: sixteen steps up and down.
func tri(ph float64) float64 {
	p := ph - math.Floor(ph)
	v := 4*math.Abs(p-0.5) - 1
	return math.Round(v*7.5) / 7.5
}

// chipNoise is white noise, held at rate samples a second: lower is grittier.
func chipNoise(t, rate float64) float64 {
	return float64(hash2(int(t*rate), 977)&0xffff)/32768 - 1
}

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
		lp += (v - lp) * 0.55
		put(b, i, lp)
	}
	return b
}

func put(b []byte, i int, v float64) {
	s := int16(clamp(v, -1, 1) * 32000)
	b[i*4], b[i*4+1] = byte(s), byte(s>>8)
	b[i*4+2], b[i*4+3] = byte(s), byte(s>>8)
}

// arpFx is notes, each step seconds, a pulse of duty d, ringing out.
func arpFx(step, d, gain float64, notes ...float64) []byte {
	total := step*float64(len(notes)) + 0.12
	return fx(total, func(t float64) float64 {
		k := int(t / step)
		if k >= len(notes) {
			k = len(notes) - 1
		}
		s := t - float64(k)*step
		f := midiFreq(notes[k])
		env := math.Exp(-s * 10)
		if k == len(notes)-1 {
			env = math.Exp(-s * 7)
		}
		return pulse(f*t, d) * env * gain
	})
}

func makeEffects() {
	// Pickups: a coin's two notes for a candy cane, a brighter three for
	// cookies, a softer three for milk.
	sfx["candy"] = arpFx(0.045, 0.25, 0.22, 88, 95)
	sfx["cookie"] = arpFx(0.04, 0.25, 0.22, 84, 88, 91, 96)
	sfx["milk"] = arpFx(0.05, 0.5, 0.18, 79, 84, 88)
	// Drops, by how well timed.
	sfx["perfect"] = fx(0.6, func(t float64) float64 {
		v := 0.0
		for k, n := range []float64{84, 88, 91, 96, 100} {
			if s := t - float64(k)*0.035; s > 0 {
				v += pulse(midiFreq(n)*s, 0.25) * math.Exp(-s*9) * 0.13
			}
		}
		if s := t - 0.17; s > 0 {
			v += bell(2093, s) * 0.18
		}
		return v
	})
	sfx["great"] = arpFx(0.04, 0.25, 0.2, 84, 88, 91, 96)
	sfx["good"] = arpFx(0.05, 0.25, 0.2, 79, 84, 88)
	sfx["ok"] = arpFx(0.06, 0.5, 0.18, 76, 79)
	sfx["chime"] = fx(0.5, func(t float64) float64 { return bell(1568, t)*0.12 + bell(2093, t-0.05)*0.08 })
	sfx["throw"] = fx(0.18, func(t float64) float64 {
		return chipNoise(t, 9000-30000*t) * math.Exp(-t*14) * 0.25
	})
	sfx["miss"] = fx(0.3, func(t float64) float64 {
		return pulse((300-700*t)*t, 0.5) * math.Exp(-t*6) * 0.2
	})
	sfx["alarm"] = fx(0.42, func(t float64) float64 {
		f := 880.0
		if int(t/0.07)%2 == 1 {
			f = 622
		}
		return pulse(f*t, 0.5) * 0.14 * math.Min(1, (0.42-t)*20)
	})
	sfx["tick"] = arpFx(0.02, 0.25, 0.14, 91)
	sfx["go"] = fx(0.7, func(t float64) float64 {
		v := 0.0
		for k, n := range []float64{72, 76, 79, 84, 88, 91, 96} {
			if s := t - float64(k)*0.045; s > 0 && s < 0.2 {
				v += pulse(midiFreq(n)*s, 0.25) * math.Exp(-s*12) * 0.16
			}
		}
		return v + jingle(t-0.1, 0)*0.5
	})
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
	Gentle     bool // softer: no echo, a slower arpeggio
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
		Chords: "C C C F Dm G G C C C C F Dm G G7 C C C C C F C D7 G C C C C F C G7 C", ChordBeats: 4, Meter: 4, BPM: 160, Drums: true, Bells: true},
	"flight1": {Melody: "C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 G4:.5 A4:.5 Bb4:.5 G4:.5 A4:1.5 G4:.5 F4:1 E4:1 F4:2 " +
		"C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 G4:.5 A4:.5 Bb4:.5 G4:.5 A4:1.5 G4:.5 F4:1 E4:1 F4:2 " +
		"G4:1.5 A4:.5 Bb4:1 G4:1 A4:1.5 Bb4:.5 C5:1 G4:1 A4:.5 B4:.5 C5:1 D5:.5 E5:.5 F5:1 E5:1 D5:1 C5:2 " +
		"C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 D5:.5 D5:.5 D5:.5 D5:.5 C5:1.5 Bb4:.5 A4:1 G4:1 F4:2",
		Chords: "F F C F F F C F C F F C F F Bb C", ChordBeats: 4, Meter: 4, BPM: 150, Drums: true, Bells: true},
	"flight2": weWishYou(168),
	"flight3": joyToTheWorld(136, false),
	"end":     weWishYou(140),
}

func weWishYou(bpm float64) Song {
	return Song{Melody: "R:2 D4:1 G4:1 G4:.5 A4:.5 G4:.5 F#4:.5 E4:1 E4:1 E4:1 A4:1 A4:.5 B4:.5 A4:.5 G4:.5 F#4:1 D4:1 D4:1 " +
		"B4:1 B4:.5 C5:.5 B4:.5 A4:.5 G4:1 E4:1 D4:.5 D4:.5 E4:1 A4:1 F#4:1 G4:2 D4:1 " +
		"G4:1 G4:1 G4:1 F#4:2 F#4:1 G4:1 F#4:1 E4:1 D4:2 A4:1 B4:1 A4:.5 A4:.5 G4:.5 G4:.5 D5:1 D4:1 D4:.5 D4:.5 E4:1 A4:1 F#4:1 G4:3",
		Chords: "D G C A7 D B7 Em A7 G G D A7 D G C D7 G", ChordBeats: 3, Meter: 3, BPM: bpm, Drums: true, Bells: true}
}

func joyToTheWorld(bpm float64, gentle bool) Song {
	return Song{Melody: "C5:1 B4:.75 A4:.25 G4:1.5 F4:.5 E4:1 D4:1 C4:1.5 G4:.5 A4:1.5 A4:.5 B4:1.5 B4:.5 C5:1.5 C5:.5 " +
		"C5:.5 B4:.5 A4:.5 G4:.5 G4:.75 F4:.25 E4:.5 C5:.5 C5:.5 B4:.5 A4:.5 G4:.5 G4:.75 F4:.25 E4:.5 E4:.5 " +
		"E4:.5 E4:.5 E4:.5 E4:.25 F4:.25 G4:1.5 F4:.25 E4:.25 D4:.5 D4:.5 D4:.5 D4:.25 E4:.25 F4:1.5 E4:.25 D4:.25 " +
		"C4:.5 C5:1 A4:.5 G4:.75 F4:.25 E4:.5 F4:.5 E4:1 D4:1 C4:2",
		Chords: "C F G C F G C C C C C C C G G7 C C G7 C C", ChordBeats: 2, Meter: 4, BPM: bpm, Drums: !gentle, Bells: !gentle, Gentle: gentle}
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
			out = append(out, note{at * beat, d * beat, 69 + 12*math.Log2(f/440)})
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

// renderTune arranges and renders a song, twice through: the second time
// with a fuller lead doubled an octave up, the arpeggio turned about.
func renderTune(s Song) []byte {
	notes, once := s.parse()
	total := 2 * once
	beat := 60 / s.BPM
	n := int(total * sampleRate)
	buf := make([]float64, n)
	add := func(at, dur float64, gain float64, voice func(s, t float64) float64) {
		i0 := int(at * sampleRate)
		i1 := min(n, i0+int(dur*sampleRate))
		for i := max(0, i0); i < i1; i++ {
			s := float64(i-i0) / sampleRate
			buf[i] += gain * voice(s, float64(i)/sampleRate)
		}
	}
	// The lead: a quarter-duty pulse, vibrato on held notes, and an echo
	// at an eighth-duty a dotted eighth behind.
	lead := func(f, dur, duty float64) func(s, t float64) float64 {
		return func(s, t float64) float64 {
			env := math.Min(1, s*250) * (0.75 + 0.25*math.Exp(-s*12))
			if rel := dur*0.92 - s; rel < 0 {
				env *= math.Max(0, 1+rel*25)
			}
			vib := 1.0
			if s > 0.18 {
				vib += 0.006 * math.Sin(2*math.Pi*5.5*s) * math.Min(1, (s-0.18)*4)
			}
			return pulse(f*vib*s, duty) * env
		}
	}
	for pass := 0.0; pass < 2; pass++ {
		for _, nt := range notes {
			f, at := midiFreq(nt.m), pass*once+nt.at
			duty := 0.25
			if pass == 1 && !s.Gentle {
				duty = 0.5
				add(at, nt.dur+0.05, 0.045, lead(2*f, nt.dur, 0.25))
			}
			add(at, nt.dur+0.05, 0.16, lead(f, nt.dur, duty))
			if !s.Gentle {
				add(at+0.75*beat, nt.dur+0.05, 0.06, lead(f, nt.dur, 0.125))
			}
		}
	}
	// The chords: an arpeggio in sixteenths (eighths when gentle), and
	// the bass in eighths on the triangle.
	chords := strings.Fields(s.Chords)
	step := beat / 4
	if s.Gentle {
		step = beat / 2
	}
	per := int(math.Ceil(once/(s.ChordBeats*beat) - 1e-9))
	for ci := 0; ci < 2*per; ci++ {
		pass, k0 := ci/per, ci%per
		tones := chordTones(chords[k0%len(chords)])
		c0 := float64(pass)*once + float64(k0)*s.ChordBeats*beat
		arp := []int{0, 1, 2, 3, 2, 1}
		if pass == 1 {
			arp = []int{3, 2, 0, 1, 2, 0}
		}
		c1 := c0 + s.ChordBeats*beat
		k := 0
		for t := c0; t < c1-1e-6; t += step {
			m := tones[arp[k%6]]
			f := midiFreq(m)
			add(t, step*1.5, 0.055, func(s, _ float64) float64 {
				return pulse(f*s, 0.125) * math.Exp(-s*18)
			})
			k++
		}
		root := tones[0] - 24
		pattern := []float64{0, 12, 7, 12}
		if s.Gentle {
			pattern = []float64{0, 7, 12, 7}
		}
		k = 0
		for t := c0; t < c1-1e-6; t += beat / 2 {
			f := midiFreq(root + pattern[k%4])
			add(t, beat/2, 0.3, func(s, _ float64) float64 {
				return tri(f*s) * math.Min(1, s*300) * math.Min(1, (beat/2-s)*60)
			})
			k++
		}
	}
	// Drums: a kick on the one, a snare on the backbeat, hats in eighths,
	// a fill at the end of every fourth bar.
	if s.Drums {
		kick := func(s, _ float64) float64 {
			f := 45 + 110*math.Exp(-s*30)
			return tri(f*s) * math.Exp(-s*12)
		}
		snare := func(s, t float64) float64 {
			return (chipNoise(t, 11000)*0.8 + tri(190*s)*0.5) * math.Exp(-s*20)
		}
		hat := func(s, t float64) float64 { return chipNoise(t, 30000) * math.Exp(-s*70) }
		bar := float64(s.Meter) * beat
		for b := 0; float64(b)*bar < total-1e-6; b++ {
			b0 := float64(b) * bar
			for k := 0; k < s.Meter*2; k++ {
				add(b0+float64(k)*beat/2, 0.06, 0.07+0.04*float64(1-k%2), hat)
			}
			fill := b%4 == 3
			for k := 0; k < s.Meter; k++ {
				t := b0 + float64(k)*beat
				switch {
				case fill && k == s.Meter-1:
					for q := 0; q < 4; q++ {
						add(t+float64(q)*beat/4, 0.15, 0.16+0.04*float64(q), snare)
					}
				case k == 0:
					add(t, 0.3, 0.55, kick)
				case s.Meter == 4 && k == 2:
					add(t, 0.3, 0.45, kick)
					add(t+beat/2, 0.3, 0.3, kick)
				case s.Meter == 3:
					add(t, 0.15, 0.17, snare)
				default:
					add(t, 0.15, 0.26, snare)
				}
			}
		}
	}
	if s.Bells {
		for t, k := beat/2, 0; t < total; t, k = t+beat, k+1 {
			add(t, 0.25, 0.5, func(s, _ float64) float64 { return jingle(s, k) })
		}
	}
	b := make([]byte, n*4)
	lp := 0.0
	for i, v := range buf {
		lp += (v - lp) * 0.6
		put(b, i, math.Tanh(lp*1.2)*0.85)
	}
	return b
}

func playSound(name string) {
	if actx == nil {
		return
	}
	b, ok := sfx[name]
	if !ok {
		return
	}
	p := actx.NewPlayerFromBytes(b)
	if name == "hohoho" || name == "naughty" || name == "merry" {
		p.SetVolume(1)
	} else {
		p.SetVolume(0.7)
	}
	p.Play()
}

// playMusic loops a tune, the last fading out; "" for quiet. A tune
// still being made starts when it's ready.
func playMusic(name string) {
	if actx == nil || name == musicID {
		return
	}
	if music != nil {
		fadeOut = music
	}
	music, musicID = nil, name
	musicLoops, musicLast = 0, 0
	musicRequested = time.Now()
	startMusic()
}

func startMusic() {
	tunesMu.Lock()
	b, ok := tunes[musicID]
	tunesMu.Unlock()
	if !ok {
		return
	}
	loop := audio.NewInfiniteLoop(bytes.NewReader(b), int64(len(b)))
	p, err := actx.NewPlayer(loop)
	if err != nil {
		log.Print(err)
		return
	}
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

// writeWavs writes every tune and sound to dir, to listen to.
func writeWavs(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	actx = nil
	makeEffects()
	out := map[string][]byte{}
	for k, v := range sfx {
		out["sfx-"+k] = v
	}
	for name, s := range songs {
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
