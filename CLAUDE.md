# Joy to the World

Santa's Christmas Eve: a world map with the real dawn sweeping west (the December sun, so the far north keeps its night longest), a city chosen at a time, and each city a side-scrolling flight over its rooftops, its skyline and monuments behind. Go + Ebitengine, 480x270, desktop and browser (WASM), controller first. Must ship before Christmas 2026.

## The game (the user's design, 2026-12-14)

- **Map** (`mapscreen.go`): pick the next city; travel is instant. A city is open until the dawn reaches it (`geo.go`, `sunrise`). The run ends when no city is open. Winning, "Around the world!", is every continent visited, and should be easy; the score is what tells skill.
- **A city** (`flight.go`): the sleigh moves up/down and forward/back within limits while the rooftops scroll. Candy canes, cookies and milk float at different heights ("Ho Ho Ho" on pickup). Children still awake pop out of windows and shine a column of light up; flying into it is "Naughty list!". A nice house has a column with one of the four face buttons: press it as the sleigh's sack passes over to drop the present (closer to the middle is Perfect).
- **Score → time**: how well a city went (`perfOf` in `run.go`) sets how much of the night it took, 0.75 to 1.75 hours, so playing well reaches more cities.
- No sleigh upgrades in v1. Nothing unlocks across runs: everything's there from the start. Each run's seed lays out every city's houses, children and goodies.

## Working

- Every action works on a gamepad (`input.go`), the keys mirroring it: WASD/arrows to fly, I/J/K/L the face buttons in their diamond (K is A, also Space).
- Each city's look is a `Style` in `skyline.go`: sky, far hills, monuments drawn by a `Painter`, rooftop kind, chimneys or windows, what its walls and roofs are made of. Its own buildings (a church, a pagoda, a brownstone) are `Special`s in `specials.go`, set among its houses now and then.
- Landmarks and houses are drawn once each and baked into sprites (`sprites.go`): moonlight on their right and top edges, shade on the left, a material's texture by colour, and lights glowing with a halo. A light is a warm bright pixel or a near-white one; white walls are shaded, so keep wall colours under that. What moves goes in a `Monument`'s `Live`, drawn every frame.
- The child at the window is drawn a pixel at a time in `kid.go`, animated from its torch's state.
- Look flags: `-showcase` puts each of a city's special buildings in turn, `-kids` makes every house a child awake.
- `make test` must pass (gofmt, vet, desktop and WASM builds). `make sim` plays whole nights by bot at five skills: check it after any timing or scoring change. `make shots` renders every city, the map and the screens to `shots/`; look at them after a visual change. One shot: `./bin/santa -mute -scene city -city Tokyo -shot out.png -frame 400`.
- Voices are macOS `say` (`make voices`); bells and the carols (all public domain) are synthesised in `sound.go`.

## Sound and rhythm

- Music and effects aim at a 16-bit console (SNES), not chiptune; they're rendered at start in `sound.go`: a flute lead (glockenspiel doubling it the second time through), Karplus-Strong harp arpeggios, a detuned-saw string pad, a plucked bass, soft drums, sleigh bells, mixed in stereo through a ping-pong echo that wraps the loop. Effects use the glockenspiel and marimba. A `Song` is a melody string (`E5:1 G5:.5 R:1`, note and beats), one chord per `ChordBeats` beats, and a meter; each tune plays twice per loop, the second time fuller. Keep a song's chord count equal to its melody's bars of chords. `-wavs dir` writes every tune and sound out to listen to.
- Presents are rhythm hits. Each nice house's `Beat` is a melody note of the flight tune, about when its column passes `passX`. For `dropWindow` seconds before it the column opens wide (`columnMax`) and narrows to `columnMin` on the beat; the sleigh's height doesn't matter, but a press counts only with the sack inside the column as it is then, and is graded by how far off the beat (PERFECT ±50ms, GREAT ±100, GOOD ±170, else OK). The flight keeps `songT` locked to the playing music's position, and to the tick when muted or simulating.
- Voices are the user's recordings. All at once: one file with a pause between lines (default `~/Documents/samples.m4a`), cut by `make samples` (`tools/split`) and named in order by `recordings/takes.txt`. Or one file per line in `recordings/` (see its README), converted by `make voices` into `assets/voice/`, with macOS `say` standing in for any not recorded. Takes named `hohoho-2.m4a` and so on are played at random. At load each is trimmed of silence, levelled and given an echo (`dressVoice`).
- Voice slots: `hohoho` a goodie, `naughty` or `coal` caught in a torch, `peek` a child coming to the window (now and then), `merry` a city done, `goodnight` the night's end.
- Two players: with two controllers the title offers 1 or 2 players; for 2, Santa then the elf press A on their own controller. In a flight (`Input.roles`), Santa's controller only steers (and pauses), the elf's only drops presents (and pauses); everywhere else, and if either controller is unplugged, every controller does everything. The keyboard always does everything. `-pads n` fakes the controller count for shots.
