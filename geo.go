package main

import "math"

// Continent is where a city is, for the run's "around the world".
type Continent int

const (
	Oceania Continent = iota
	Asia
	Europe
	Africa
	SouthAmerica
	NorthAmerica
	continentCount
)

var continentNames = [continentCount]string{"Oceania", "Asia", "Europe", "Africa", "S. America", "N. America"}
var continentShort = [continentCount]string{"OC", "AS", "EU", "AF", "SA", "NA"}

// City is a stop on the night: where it is on the globe and whose it is.
type City struct {
	Name      string
	Country   string
	Lat, Lon  float64
	Continent Continent
}

// cities, east to west as the night finds them.
var cities = []City{
	{"Auckland", "New Zealand", -36.85, 174.76, Oceania},
	{"Sydney", "Australia", -33.87, 151.21, Oceania},
	{"Tokyo", "Japan", 35.68, 139.69, Asia},
	{"Seoul", "South Korea", 37.57, 126.98, Asia},
	{"Beijing", "China", 39.90, 116.40, Asia},
	{"Hong Kong", "China", 22.32, 114.17, Asia},
	{"Bangkok", "Thailand", 13.76, 100.50, Asia},
	{"Mumbai", "India", 19.08, 72.88, Asia},
	{"Dubai", "UAE", 25.20, 55.27, Asia},
	{"Moscow", "Russia", 55.76, 37.62, Europe},
	{"Nairobi", "Kenya", -1.29, 36.82, Africa},
	{"Cairo", "Egypt", 30.04, 31.24, Africa},
	{"Cape Town", "South Africa", -33.92, 18.42, Africa},
	{"Rome", "Italy", 41.90, 12.50, Europe},
	{"Lagos", "Nigeria", 6.52, 3.38, Africa},
	{"Paris", "France", 48.86, 2.35, Europe},
	{"London", "United Kingdom", 51.51, -0.13, Europe},
	{"Reykjavik", "Iceland", 64.15, -21.94, Europe},
	{"Rio de Janeiro", "Brazil", -22.91, -43.17, SouthAmerica},
	{"Buenos Aires", "Argentina", -34.60, -58.38, SouthAmerica},
	{"New York", "USA", 40.71, -74.01, NorthAmerica},
	{"Mexico City", "Mexico", 19.43, -99.13, NorthAmerica},
	{"San Francisco", "USA", 37.77, -122.42, NorthAmerica},
	{"Honolulu", "USA", 21.31, -157.86, Oceania},
}

func cityByName(name string) int {
	for i, c := range cities {
		if c.Name == name {
			return i
		}
	}
	return -1
}

// The sun on Christmas Eve stands 23.44° south of the equator, so the far
// north's night is long and the south's short: Reykjavik keeps its dark
// hours after the dawn has found Cape Town.
const declination = -23.44 * math.Pi / 180

// dawnOffset sets where the dawn starts: just east of New Zealand, the
// night's first stop, a couple of hours from its sunrise.
const dawnOffset = 135.0

// halfDay is the sun's hour angle at sunrise at a latitude, in degrees:
// 90 at the equator, less in the north in December, 0 in the polar night
// and 180 in the polar day.
func halfDay(lat float64) float64 {
	c := -math.Tan(lat*math.Pi/180) * math.Tan(declination)
	return math.Acos(clamp(c, -1, 1)) * 180 / math.Pi
}

// westOfDateline is how far west of the date line a longitude is, 0 to 360.
func westOfDateline(lon float64) float64 {
	return math.Mod(180-lon+720, 360)
}

// sunrise is the hour of the night the dawn reaches a place.
func sunrise(lat, lon float64) float64 {
	return (westOfDateline(lon) - halfDay(lat) + dawnOffset) / 15
}

// dawnLon is the longitude the dawn has reached at a latitude at hour t:
// east of it is morning. Below -180 the whole latitude is day.
func dawnLon(lat, t float64) float64 {
	return 180 - (15*t - dawnOffset + halfDay(lat))
}

func (c City) Sunrise() float64 { return sunrise(c.Lat, c.Lon) }
