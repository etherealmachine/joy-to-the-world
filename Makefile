.PHONY: run build test shots wasm serve sim voices samples

build:
	go build -o bin/santa .

run: build
	./bin/santa

test:
	gofmt -l . | (! grep .) && go vet . && go build -o bin/santa . && GOOS=js GOARCH=wasm go build -o /dev/null .

# How a night goes at five skills, played by the bot.
sim: build
	./bin/santa -sim -seed 42

# Every city at a moment of its flight, the map, and the screens, into shots/.
shots: build
	@mkdir -p shots
	@for c in Auckland Sydney Tokyo Seoul Beijing "Hong Kong" Bangkok Mumbai Dubai Moscow Nairobi Cairo "Cape Town" Rome Lagos Paris London Reykjavik "Rio de Janeiro" "Buenos Aires" "New York" "Mexico City" "San Francisco" Honolulu; do \
		f=$$(echo $$c | tr -d ' ' | tr A-Z a-z); ./bin/santa -mute -seed 3 -scene city -city "$$c" -shot shots/$$f.png -frame 400 >/dev/null 2>&1; done
	@./bin/santa -mute -seed 3 -scene map -hour 14 -shot shots/map.png -frame 10 >/dev/null 2>&1
	@./bin/santa -mute -seed 3 -shot shots/title.png -frame 90 >/dev/null 2>&1
	@./bin/santa -mute -seed 3 -scene results -city Paris -shot shots/results.png -frame 90 >/dev/null 2>&1
	@./bin/santa -mute -seed 3 -scene end -shot shots/end.png -frame 300 >/dev/null 2>&1
	@ls shots

# The browser build: web/ is the page, served on :8080.
wasm:
	@mkdir -p web
	GOOS=js GOARCH=wasm go build -o web/santa.wasm .
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/

serve: wasm
	cd web && python3 -m http.server 8080

# The voices: your recordings in recordings/ (any of m4a, wav, aiff, mp3,
# caf; several takes as hohoho.m4a, hohoho-2.m4a...), else macOS's say.
REC ?= recordings
voices:
	@for spec in "hohoho|Ralph|Ho! Ho! Ho!" "naughty|Bad News|Naughty list!" "merry|Ralph|Merry Christmas to all, and to all a good night!" "nice|Ralph|Nice!"; do \
		IFS='|' read f v t <<<"$$spec"; found=0; \
		for r in $(REC)/$$f.* $(REC)/$$f-*.*; do \
			[ -f "$$r" ] || continue; found=1; b=$$(basename "$$r"); b=$${b%.*}; \
			afconvert -f WAVE -d LEI16@44100 -c 1 "$$r" assets/voice/$$b.wav && echo "$$b: from $$r"; \
		done; \
		if [ $$found = 0 ]; then say -v "$$v" -r 150 -o /tmp/santa-$$f.aiff "$$t" && \
			afconvert -f WAVE -d LEI16@44100 -c 1 /tmp/santa-$$f.aiff assets/voice/$$f.wav && echo "$$f: say"; fi; \
	done

# Every voice from one recording, a pause between lines, named in order by
# recordings/takes.txt.
SAMPLES ?= $(HOME)/Documents/samples.m4a
samples:
	afconvert -f WAVE -d LEI16@44100 -c 1 "$(SAMPLES)" /tmp/santa-samples.wav
	go run ./tools/split -in /tmp/santa-samples.wav -names recordings/takes.txt -out assets/voice
