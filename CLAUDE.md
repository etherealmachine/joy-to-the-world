# Joy to the World

Santa's Christmas Eve: a world map with the real dawn sweeping west (the December sun, so the far north keeps its night longest), a city chosen at a time, and each city a side-scrolling flight over its rooftops, its skyline and monuments behind. Go + Ebitengine, 480x270, desktop and browser (WASM), controller first. Must ship before Christmas 2026.

## The game (the user's design, 2026-12-14)

- **Map** (`mapscreen.go`): pick the next city; travel is instant. A city is open until the dawn reaches it (`geo.go`, `sunrise`). The run ends when no city is open. Winning, "Around the world!", is every continent visited, and should be easy; the score is what tells skill.
- **A city** (`flight.go`): the sleigh moves up/down and forward/back within limits while the rooftops scroll. Candy canes, cookies and milk float at different heights ("Ho Ho Ho" on pickup). Children still awake pop out of windows and shine a column of light up; flying into it is "Naughty list!". A nice house has a column with one of the four face buttons: press it as the sleigh's sack passes over to drop the present (closer to the middle is Perfect).
- **Score → time**: how well a city went (`perfOf` in `run.go`) sets how much of the night it took, 0.75 to 1.75 hours, so playing well reaches more cities.
- No sleigh upgrades in v1. Nothing unlocks across runs: everything's there from the start. Each run's seed lays out every city's houses, children and goodies.

## Working

- Every action works on a gamepad (`input.go`), the keys mirroring it: WASD/arrows to fly, I/J/K/L the face buttons in their diamond (K is A, also Space).
- Each city's look is a `Style` in `skyline.go`: sky, far hills, monuments drawn by a `Painter`, rooftop kind, chimneys or windows.
- `make test` must pass (gofmt, vet, desktop and WASM builds). `make sim` plays whole nights by bot at five skills: check it after any timing or scoring change. `make shots` renders every city, the map and the screens to `shots/`; look at them after a visual change. One shot: `./bin/santa -mute -scene city -city Tokyo -shot out.png -frame 400`.
- Voices are macOS `say` (`make voices`); bells and the carols (all public domain) are synthesised in `sound.go`.
