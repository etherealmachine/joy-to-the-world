//go:build js

package main

import (
	"syscall/js"
	"time"
)

// loadingStep tells the page's loading bar how far the game's start has
// got, 0 to 1, then sleeps a frame or so: in a browser that hands the
// page its one thread back, long enough for it to draw the bar.
func loadingStep(frac float64) {
	if f := js.Global().Get("santaLoading"); f.Type() == js.TypeFunction {
		f.Invoke(frac)
	}
	time.Sleep(25 * time.Millisecond)
}

// loadingDone tells the page the first frame's drawn: away with the bar.
func loadingDone() {
	if f := js.Global().Get("santaReady"); f.Type() == js.TypeFunction {
		f.Invoke()
	}
}
