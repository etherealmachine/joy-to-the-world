package main

import "math"

// Run is one Christmas Eve: the hour of the night, where Santa's been and
// how well.
type Run struct {
	Seed  uint64
	T     float64 // hours since the night began
	Done  map[int]*CityResult
	Order []int // cities in the order flown
	Last  int   // the city Santa's at, -1 at the North Pole
	Easy  bool  // no torches, and any face button drops a present

	Score, Presents, Houses, Perfect, Goodies, Naughty int
}

// CityResult is how a city went.
type CityResult struct {
	Presents, Houses, Perfect int
	Candy, Cookies, Milk      int
	GoodiesMax                int
	Naughty                   int
	Score                     int
	Hours                     float64 // the night it took
	Perf                      float64 // 0 to 1
}

func NewRun(seed uint64) *Run {
	return &Run{Seed: seed, Done: map[int]*CityResult{}, Last: -1}
}

// Open is whether a city can still be flown to: not yet done, and still dark.
func (r *Run) Open(i int) bool {
	return r.Done[i] == nil && r.T < cities[i].Sunrise()
}

// Over is whether the dawn has every city left.
func (r *Run) Over() bool {
	for i := range cities {
		if r.Open(i) {
			return false
		}
	}
	return true
}

// Continents are where Santa's been.
func (r *Run) Continents() (been [continentCount]bool, n int) {
	for i := range r.Done {
		c := cities[i].Continent
		if !been[c] {
			been[c] = true
			n++
		}
	}
	return been, n
}

// AroundTheWorld is the run's win: every continent visited.
func (r *Run) AroundTheWorld() bool {
	_, n := r.Continents()
	return n == int(continentCount)
}

// The night a city takes: from slowest to quickest as it goes worse to
// better. Cookies, milk and presents well dropped keep the reindeer quick.
const (
	slowestHours  = 1.75
	quickestHours = 0.75
)

func hoursFor(perf float64) float64 {
	return slowestHours - (slowestHours-quickestHours)*clamp(perf, 0, 1)
}

// perfOf is how well a city went, 0 to 1: the houses most, the goodies
// some, and every naughty light a tenth off.
func perfOf(c *CityResult) float64 {
	h, g := 1.0, 1.0
	if c.Houses > 0 {
		h = (float64(c.Presents) + 0.5*float64(c.Perfect)) / (1.5 * float64(c.Houses))
	}
	if c.GoodiesMax > 0 {
		g = float64(c.Candy+c.Cookies+c.Milk) / float64(c.GoodiesMax)
	}
	return clamp(0.65*h+0.35*g-0.1*float64(c.Naughty), 0, 1)
}

// Finish records a city flown and moves the night on.
func (r *Run) Finish(f *Flight) {
	c := f.Result()
	c.Perf = perfOf(c)
	c.Hours = hoursFor(c.Perf)
	r.Done[f.city] = c
	r.Order = append(r.Order, f.city)
	r.Last = f.city
	r.T += c.Hours
	r.Score += c.Score
	r.Presents += c.Presents
	r.Houses += c.Houses
	r.Perfect += c.Perfect
	r.Goodies += c.Candy + c.Cookies + c.Milk
	r.Naughty += c.Naughty
}

// Difficulty rises a little through the night, 0 to 1.
func (r *Run) Difficulty() float64 { return math.Min(1, float64(len(r.Order))/16) }

// fakeEnd fills a run for a look at the end screen.
func (r *Run) fakeEnd() {
	for i, c := range cities {
		if i%4 == 3 {
			continue
		}
		res := &CityResult{Presents: 9, Houses: 11, Perfect: 5, Candy: 20, Cookies: 6, Milk: 5, GoodiesMax: 40, Score: 1800}
		res.Perf = perfOf(res)
		res.Hours = hoursFor(res.Perf)
		r.Done[i] = res
		r.Order = append(r.Order, i)
		r.Score += res.Score
		r.Presents += res.Presents
		r.Houses += res.Houses
		r.Perfect += res.Perfect
		r.T = c.Sunrise()
	}
	r.T = 27
}

func hm(h float64) (int, int) {
	m := int(math.Round(h * 60))
	return m / 60, m % 60
}
