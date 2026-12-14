// Command split cuts one recording of several lines, with a pause between
// each, into a clip per line, named in order from a list.
//
//	split -in samples.wav -names recordings/takes.txt -out assets/voice
//
// The input is 16-bit mono PCM WAV (make samples converts to it). The list
// has a name per clip, in the order spoken; a name given twice is a second
// take (hohoho, hohoho-2...); "skip" drops a clip. With -list, it only
// prints the clips it hears.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	in := flag.String("in", "", "16-bit mono WAV")
	names := flag.String("names", "", "a name per clip, one a line")
	out := flag.String("out", "", "folder for the clips")
	list := flag.Bool("list", false, "only print the clips heard")
	gap := flag.Float64("gap", 0.7, "seconds of quiet that part two clips")
	flag.Parse()

	pcm, rate, err := readWav(*in)
	if err != nil {
		log.Fatal(err)
	}
	clips := find(pcm, rate, *gap)
	if *list || *names == "" {
		for i, c := range clips {
			fmt.Printf("%2d  %5.1fs – %5.1fs  (%.1fs)\n", i+1, float64(c[0])/float64(rate), float64(c[1])/float64(rate), float64(c[1]-c[0])/float64(rate))
		}
		return
	}
	var want []string
	f, err := os.Open(*names)
	if err != nil {
		log.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if i := strings.Index(l, "#"); i >= 0 {
			l = strings.TrimSpace(l[:i])
		}
		if l != "" {
			want = append(want, l)
		}
	}
	if len(want) != len(clips) {
		log.Printf("heard %d clips but %s names %d: naming the first %d", len(clips), *names, len(want), min(len(want), len(clips)))
	}
	seen := map[string]int{}
	for i := 0; i < len(clips) && i < len(want); i++ {
		name := want[i]
		if name == "skip" {
			continue
		}
		seen[name]++
		file := name
		if seen[name] > 1 {
			file = fmt.Sprintf("%s-%d", name, seen[name])
		}
		c := clips[i]
		if err := writeWav(filepath.Join(*out, file+".wav"), pcm[c[0]:c[1]], rate); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-10s %.1fs\n", file, float64(c[1]-c[0])/float64(rate))
	}
}

// find is where the clips are: stretches loud enough, parted by gap
// seconds of quiet, a little padding kept either side.
func find(pcm []int16, rate int, gap float64) [][2]int {
	w := rate / 20 // 50ms
	var env []float64
	peak := 0.0
	for k := 0; k+w <= len(pcm); k += w {
		sum := 0.0
		for _, v := range pcm[k : k+w] {
			sum += float64(v) * float64(v)
		}
		e := math.Sqrt(sum / float64(w))
		env = append(env, e)
		peak = math.Max(peak, e)
	}
	loud := func(i int) bool { return env[i] > peak*0.04 }
	var clips [][2]int
	quiet := int(gap * 20)
	start, last := -1, -1
	for i := range env {
		if !loud(i) {
			continue
		}
		if start >= 0 && i-last > quiet {
			clips = append(clips, [2]int{start, last})
			start = -1
		}
		if start < 0 {
			start = i
		}
		last = i
	}
	if start >= 0 {
		clips = append(clips, [2]int{start, last})
	}
	var out [][2]int
	for _, c := range clips {
		if c[1]-c[0] < 4 { // under 0.2s: a breath, a click
			continue
		}
		a := max(0, c[0]*w-rate/10)
		b := min(len(pcm), (c[1]+1)*w+rate/4)
		out = append(out, [2]int{a, b})
	}
	return out
}

func readWav(path string) ([]int16, int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}
	if len(b) < 12 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, 0, fmt.Errorf("%s: not a WAV", path)
	}
	rate, ch, bits := 0, 0, 0
	for i := 12; i+8 <= len(b); {
		id, size := string(b[i:i+4]), int(binary.LittleEndian.Uint32(b[i+4:i+8]))
		body := b[i+8:]
		switch id {
		case "fmt ":
			ch = int(binary.LittleEndian.Uint16(body[2:4]))
			rate = int(binary.LittleEndian.Uint32(body[4:8]))
			bits = int(binary.LittleEndian.Uint16(body[14:16]))
		case "data":
			if ch != 1 || bits != 16 {
				return nil, 0, fmt.Errorf("%s: want 16-bit mono, have %d-bit, %d channels", path, bits, ch)
			}
			n := min(size, len(body)) / 2
			pcm := make([]int16, n)
			binary.Read(bytes.NewReader(body[:n*2]), binary.LittleEndian, pcm)
			return pcm, rate, nil
		}
		i += 8 + size + size%2
	}
	return nil, 0, fmt.Errorf("%s: no data", path)
}

func writeWav(path string, pcm []int16, rate int) error {
	var w bytes.Buffer
	n := len(pcm) * 2
	for _, v := range []any{[]byte("RIFF"), uint32(36 + n), []byte("WAVEfmt "), uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16), []byte("data"), uint32(n)} {
		binary.Write(&w, binary.LittleEndian, v)
	}
	binary.Write(&w, binary.LittleEndian, pcm)
	return os.WriteFile(path, w.Bytes(), 0o644)
}
