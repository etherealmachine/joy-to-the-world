package main

import (
	"bytes"
	"embed"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// The voices are macOS's say, made by `make voices`; the bells and the
// carols are made here, at start, from sines.

//go:embed assets/voice/*.wav
var voiceFS embed.FS

const sampleRate = 44100

var (
	actx    *audio.Context
	sfx     = map[string][]byte{}
	tunes   = map[string][]byte{}
	music   *audio.Player
	musicID string
	fadeOut *audio.Player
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
	sfx["pickup"] = synth(0.25, func(t float64) float64 {
		n := 2093.0
		if t > 0.06 {
			n = 2637
		}
		return bell(n, math.Mod(t, 0.06)) * 0.35
	})
	sfx["chime"] = synth(0.9, func(t float64) float64 {
		v := 0.0
		for k, n := range []float64{1047, 1319, 1568, 2093} {
			if s := t - float64(k)*0.07; s > 0 {
				v += bell(n, s) * 0.22
			}
		}
		return v
	})
	sfx["drop"] = synth(0.3, func(t float64) float64 {
		f := 900 - 2000*t
		return math.Sin(2*math.Pi*f*t) * math.Exp(-t*8) * 0.25
	})
	sfx["miss"] = synth(0.3, func(t float64) float64 {
		return math.Sin(2*math.Pi*(110-120*t)*t) * math.Exp(-t*12) * 0.6
	})
	sfx["tick"] = synth(0.05, func(t float64) float64 { return bell(1760, t) * 0.15 })
	sfx["go"] = synth(0.8, func(t float64) float64 { return jingle(t, 0) * 0.6 })
	tunes["flight"] = song(jingleBells, 168, true)
	tunes["map"] = song(silentNight, 92, false)
	tunes["title"] = song(deckTheHalls, 120, false)
	tunes["end"] = song(weWish, 132, false)
}

// bell is a struck bell at frequency n, s seconds after it's struck.
func bell(n, s float64) float64 {
	if s < 0 {
		return 0
	}
	a := math.Min(1, s*400)
	return a * (math.Sin(2*math.Pi*n*s)*math.Exp(-s*5) +
		0.4*math.Sin(2*math.Pi*n*2.76*s)*math.Exp(-s*9) +
		0.2*math.Sin(2*math.Pi*n*5.4*s)*math.Exp(-s*14))
}

// jingle is a shake of sleigh bells, s seconds after it, seeded by k.
func jingle(s float64, k int) float64 {
	if s < 0 {
		return 0
	}
	v := 0.0
	for i, n := range []float64{5200, 6100, 7300, 8100} {
		d := s - float64(i)*0.012 - float64(k%3)*0.004
		if d > 0 {
			v += math.Sin(2*math.Pi*n*d) * math.Exp(-d*30)
		}
	}
	return v * 0.25
}

// synth renders secs of a mono voice to the context's stereo 16-bit.
func synth(secs float64, voice func(t float64) float64) []byte {
	n := int(secs * sampleRate)
	b := make([]byte, n*4)
	for i := 0; i < n; i++ {
		put(b, i, voice(float64(i)/sampleRate))
	}
	return b
}

func put(b []byte, i int, v float64) {
	s := int16(clamp(v, -1, 1) * 32000)
	b[i*4], b[i*4+1] = byte(s), byte(s>>8)
	b[i*4+2], b[i*4+3] = byte(s), byte(s>>8)
}

// A tune is notes and their beats, "E5:1 G5:.5 R:1", and a bass line a
// note to a bar.
type tune struct {
	melody, bass string
	bar          float64 // beats a bar
}

var jingleBells = tune{
	melody: "E5:1 E5:1 E5:2 E5:1 E5:1 E5:2 E5:1 G5:1 C5:1.5 D5:.5 E5:4 " +
		"F5:1 F5:1 F5:1.5 F5:.5 F5:1 E5:1 E5:1 E5:.5 E5:.5 E5:1 D5:1 D5:1 E5:1 D5:2 G5:2 " +
		"E5:1 E5:1 E5:2 E5:1 E5:1 E5:2 E5:1 G5:1 C5:1.5 D5:.5 E5:4 " +
		"F5:1 F5:1 F5:1.5 F5:.5 F5:1 E5:1 E5:1 E5:.5 E5:.5 G5:1 G5:1 F5:1 D5:1 C5:4",
	bass: "C3 C3 C3 C3 F3 C3 D3 G3 C3 C3 C3 C3 F3 C3 G3 C3",
	bar:  4,
}

var silentNight = tune{
	melody: "G4:1.5 A4:.5 G4:1 E4:3 G4:1.5 A4:.5 G4:1 E4:3 D5:2 D5:1 B4:3 C5:2 C5:1 G4:3 " +
		"A4:2 A4:1 C5:1.5 B4:.5 A4:1 G4:1.5 A4:.5 G4:1 E4:3 A4:2 A4:1 C5:1.5 B4:.5 A4:1 G4:1.5 A4:.5 G4:1 E4:3 " +
		"D5:2 D5:1 F5:1.5 D5:.5 B4:1 C5:3 E5:3 C5:1.5 G4:.5 E4:1 G4:1.5 F4:.5 D4:1 C4:6",
	bass: "C3 C3 C3 C3 G2 G2 C3 C3 F2 F2 C3 C3 F2 F2 C3 C3 G2 G2 C3 C3 C3 G2 C3 C3",
	bar:  3,
}

var deckTheHalls = tune{
	melody: "C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 G4:.5 A4:.5 Bb4:.5 G4:.5 A4:1.5 G4:.5 F4:1 E4:1 F4:2 " +
		"C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 G4:.5 A4:.5 Bb4:.5 G4:.5 A4:1.5 G4:.5 F4:1 E4:1 F4:2 " +
		"G4:1.5 A4:.5 Bb4:1 G4:1 A4:1.5 Bb4:.5 C5:1 G4:1 A4:.5 B4:.5 C5:1 D5:.5 E5:.5 F5:1 E5:1 D5:1 C5:2 " +
		"C5:1.5 Bb4:.5 A4:1 G4:1 F4:1 G4:1 A4:1 F4:1 D5:.5 D5:.5 D5:.5 D5:.5 C5:1.5 Bb4:.5 A4:1 G4:1 F4:2",
	bass: "F3 F3 C3 F3 F3 F3 C3 F3 C3 C3 C3 C3 F3 Bb2 C3 F3",
	bar:  4,
}

var weWish = tune{
	melody: "R:2 D4:1 G4:1 G4:.5 A4:.5 G4:.5 F#4:.5 E4:1 E4:1 E4:1 A4:1 A4:.5 B4:.5 A4:.5 G4:.5 F#4:1 D4:1 D4:1 " +
		"B4:1 B4:.5 C5:.5 B4:.5 A4:.5 G4:1 E4:1 D4:.5 D4:.5 E4:1 A4:1 F#4:1 G4:3",
	bass: "G2 G2 C3 A2 D3 B2 E3 C3 D3 G2",
	bar:  3,
}

var noteIndex = map[string]int{"C": 0, "C#": 1, "Db": 1, "D": 2, "D#": 3, "Eb": 3, "E": 4, "F": 5, "F#": 6, "Gb": 6, "G": 7, "G#": 8, "Ab": 8, "A": 9, "A#": 10, "Bb": 10, "B": 11}

// freq is a note's pitch, "F#4".
func freq(n string) float64 {
	oct, _ := strconv.Atoi(n[len(n)-1:])
	semi := noteIndex[n[:len(n)-1]] + 12*(oct+1)
	return 440 * math.Pow(2, float64(semi-69)/12)
}

// song renders a tune at bpm, sleigh bells on the beat if jingles, the
// bass a soft pluck on the bar's first beat and its middle.
func song(tn tune, bpm float64, jingles bool) []byte {
	type ev struct {
		at, f, dur float64
	}
	var mel []ev
	beat := 60 / bpm
	at := 0.0
	for _, tok := range strings.Fields(tn.melody) {
		p := strings.Split(tok, ":")
		d, _ := strconv.ParseFloat(p[1], 64)
		if p[0] != "R" {
			mel = append(mel, ev{at, freq(p[0]), d * beat})
		}
		at += d * beat
	}
	total := at
	var bass []ev
	for i, n := range strings.Fields(tn.bass) {
		t0 := float64(i) * tn.bar * beat
		if t0 >= total {
			break
		}
		f := freq(n)
		bass = append(bass, ev{t0, f, tn.bar * beat / 2})
		if tn.bar == 4 {
			bass = append(bass, ev{t0 + 2*beat, f * 1.5, tn.bar * beat / 2})
		} else {
			bass = append(bass, ev{t0 + beat, f * 1.5, beat}, ev{t0 + 2*beat, f * 2, beat})
		}
	}
	n := int(total * sampleRate)
	buf := make([]float64, n)
	add := func(e ev, gain float64, voice func(f, s, d float64) float64) {
		i0 := int(e.at * sampleRate)
		i1 := min(n, i0+int((e.dur+1.2)*sampleRate))
		for i := i0; i < i1; i++ {
			s := float64(i-i0) / sampleRate
			buf[i] += gain * voice(e.f, s, e.dur)
		}
	}
	for _, e := range mel {
		add(e, 0.28, func(f, s, d float64) float64 {
			// A celesta-ish bell, and a soft flute under it held for the note.
			v := bell(f, s)
			if s < d {
				env := math.Min(1, s*30) * math.Min(1, (d-s)*20)
				v += 0.35 * env * math.Sin(2*math.Pi*f*s)
			}
			return v
		})
	}
	for _, e := range bass {
		add(e, 0.22, func(f, s, d float64) float64 {
			return math.Exp(-s*3) * (math.Sin(2*math.Pi*f*s) + 0.3*math.Sin(4*math.Pi*f*s)) * math.Min(1, s*200)
		})
	}
	if jingles {
		rng := rand.New(rand.NewPCG(1, 2))
		for t := 0.0; t < total; t += beat / 2 {
			k := rng.IntN(3)
			e := ev{t, 0, 0.2}
			g := 0.18
			if math.Mod(t/beat, 1) > 0.1 {
				g = 0.09
			}
			add(e, g, func(_, s, _ float64) float64 { return jingle(s, k) })
		}
	}
	b := make([]byte, n*4)
	for i, v := range buf {
		put(b, i, math.Tanh(v*1.1)*0.8)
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

// playMusic loops a tune, the last fading out; "" for quiet.
func playMusic(name string) {
	if actx == nil || name == musicID {
		return
	}
	if music != nil {
		fadeOut = music
	}
	music, musicID = nil, name
	b, ok := tunes[name]
	if !ok {
		return
	}
	loop := audio.NewInfiniteLoop(bytes.NewReader(b), int64(len(b)))
	p, err := actx.NewPlayer(loop)
	if err != nil {
		log.Print(err)
		return
	}
	p.SetVolume(0.45)
	p.Play()
	music = p
}

func updateSound() {
	if fadeOut != nil {
		v := fadeOut.Volume() - 0.02
		if v <= 0 {
			fadeOut.Close()
			fadeOut = nil
		} else {
			fadeOut.SetVolume(v)
		}
	}
}
