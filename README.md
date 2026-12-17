# Joy to the World

It's Christmas Eve, and you're Santa. Eight cities a night, a different eight every time, and the dawn sweeping round the globe behind you. Over each rooftop skyline, catch the cookies, milk and candy canes, keep out of the torchlight of children who should be asleep, and drop presents down each house's column of light in time with the carols.

**[Play it in your browser](https://etherealmachine.github.io/joy-to-the-world/)**: a controller is best, but a keyboard works too.

## How to play

- **The map:** the sleigh flies itself west to each of the night's cities as the dawn follows. Play a city badly and it takes longer, and the sun may beat you to the next. Visit every continent to get around the world.
- **A city:** fly Santa up and down, and forward and back.
  - Treats give points.
  - A child's torch puts you on the naughty list.
  - Fly into a house's column of light and Santa holds over it. Press the button shown as the column narrows; the closer to the beat of the music, the better the drop.
- **Your score:** how well each city goes decides how much of the night it uses, and so how far round the world you get.

| | Controller | Keyboard |
|---|---|---|
| Fly | Left stick / d-pad | WASD / arrows |
| Drop a present | A B X Y | K L J I |
| Pause | Start | Esc |

On the title:
- **Tutorial:** a gentle practice run.
- **Easy:** no torches, and any button drops a present.
- **2 players:** with two controllers, one player steers Santa and the other drops the presents.

## Building

You need Go 1.26.

```bash
make run      # play on the desktop
make serve    # the web build, at http://localhost:8080
make test     # gofmt, vet, and both builds
```

## Credits

- **Code and art:** made with [Ebitengine](https://ebitengine.org). The music and sound effects are synthesised when the game starts.
- **Carols:** all in the public domain: Jingle Bells, Deck the Halls, We Wish You a Merry Christmas, Joy to the World, and Silent Night.
- **Santa's voice:** recorded by the author.
- **Font:** [Press Start 2P](https://fonts.google.com/specimen/Press+Start+2P) by Cody "CodeMan38" Boisclair, under the SIL Open Font License; see [assets/fonts/OFL.txt](assets/fonts/OFL.txt).
