# Space Invaders emulator

An emulator of the 1978 Space Invaders arcade machine (the Midway 8080
board), written in Go so that it runs **in your browser, with nothing to
install**, and on the desktop. It looks like an upright arcade cabinet (our
own art, in the style of Midway's), with the CRT's glow, the coloured screen
overlay and the moon backdrop; on small screens, simply the screen. Play it
with the keyboard, the mouse, touch or a gamepad, with the sound board's
circuits emulated.

## Contents

- [Playing it in the browser](#playing-it-in-the-browser)
- [Playing it on the desktop](#playing-it-on-the-desktop)
- [Options](#options)
- [ROMs](#roms)
- [Controls](#controls)
- [How it's made](#how-its-made)
  - [Building the browser version](#building-the-browser-version)
- [The Java version](#the-java-version)
- [Credits](#credits)
- [Licence](#licence)

## Playing it in the browser

Open **<https://rbscholtus.github.io/Space-Invaders/>** in a current
Chrome, Firefox, Edge or Safari, and drop your `invaders.zip` on the page
(or click the screen, or press `O`, to pick it). It's remembered for your next visit; `F` forgets
it. Nothing is uploaded: the ROMs stay in your browser. On a phone or
tablet, tap the screen to pick the file; Android may list media apps first,
so choose Files (or My Files) to find the zip.

The sound starts with your first key press, click or tap, as browsers ask.

## Playing it on the desktop

There are no ready-made downloads yet; Go builds it for you. You need
[Go](https://go.dev/dl/) 1.27 and your own ROMs (below). On Linux,
Ebitengine also needs a few system packages (see its install guide).

To install it without downloading the source yourself:

```sh
go install github.com/rbscholtus/Space-Invaders/cmd/invaders@latest
invaders -roms path/to/invaders.zip
```

Go puts `invaders` in `~/go/bin` (`go env GOPATH` shows where); add that to
your `PATH`, or run it from there.

Or get the source and run it from there:

```sh
git clone https://github.com/rbscholtus/Space-Invaders.git
cd Space-Invaders
go run ./cmd/invaders -roms path/to/invaders.zip
```

`-roms` also takes a folder with the four files. Without it, the emulator
uses `roms/invaders.zip` (in the folder you run it from) if it's there, or
the set you loaded last time, or asks for one: drop it on the window.

## Options

Press `Tab` (or click the coin door's lock, or double-click the marquee) for
the settings: lives, the bonus life, the view, the volume and the sound,
and About. They're remembered. You can also give them at start, on the
desktop as flags and in the browser in the address (for example
`?lives=5&bonus1000`). One given at start wins over the remembered setting;
the default applies when neither is there.

| Option | Desktop (command line) | Browser (address) | Default |
|---|---|---|---|
| Lives per game | `-lives 3`…`6` | `?lives=3`…`6` | 3 |
| The bonus life at 1000 points, not 1500 | `-bonus1000` | `?bonus1000` | off: 1500 |
| The volume | `-volume 0`…`100` | `?volume=0`…`100` | 50 |
| The cabinet, or the picture alone; `auto` chooses by the window's size | `-view auto`, `cabinet`, `screen` | `?view=auto`, `cabinet`, `screen` | `auto` |
| The CRT monitor, or the plain picture | `-shader crt`, `clean` | `?shader=crt`, `clean` | `crt` |
| Outline where the controls answer (`F3` switches it) | `-targets` | `?targets` | off |
| Your ROMs: a zip or a folder | `-roms` *file or folder* | (drop or pick them) | `roms/invaders.zip` if it's there, else the set you loaded last |

## ROMs

The game's ROMs are copyrighted, so this project doesn't include or download
them. You'll need your own copy of the MAME `invaders` ROM set
(`invaders.zip`, or the files `invaders.h`, `.g`, `.f` and `.e`; renamed
files are recognised by their contents). Without ROMs, the screen says how
to load them and lists the controls.

Your HI-SCORE is remembered too, in the browser and on the desktop, until
you press `F`.

## Controls

With the mouse or a finger, press the cabinet's own buttons. On a phone,
or zoomed in past them on a tablet (pinch), the picture shows alone, with
big touch buttons: COIN, 1P, 2P, `<`, `>` and FIRE.

**In the game:**

| | Keyboard | Gamepad | Mouse | Touch |
|---|---|---|---|---|
| Move | `←` `→`, `A` `D` | d-pad, left stick | hold the cabinet's `<` `>` | hold `<` `>` |
| Fire | `Space`, `↑`, `W` | A | hold FIRE | hold FIRE |
| Insert a coin | `5`, `C` | Select | click the instruction plate or a coin slot | tap the plate or a coin slot; COIN |
| 1 or 2 players | `1`, `2` | Start, Y | 1P, 2P | 1P, 2P |
| Pause or resume | `P` | | click the screen | tap the screen |
| Settings | `Tab` | | click the coin door's lock, double-click the marquee | tap the lock, double-tap the marquee |
| Mute, volume | `M`, `-` `=` | | on the settings card | on the settings card |
| The cabinet, or the picture alone | `V` | | | zoom in past the buttons |
| Zoom | Cmd/Ctrl `+` `−`, scrolling | | scrolling | pinch |
| Back to the usual view | Cmd/Ctrl `0` | | double-click beside the screen | double-tap beside the screen |
| Tilt | `T` | | | |
| Outline where the controls answer | `F3` | | | |

The game also pauses while its window or tab isn't in front.

**On the ROM screen** (no ROMs loaded):

| | Keyboard | Mouse | Touch |
|---|---|---|---|
| Open your ROM files (browser) | `O` | click the screen, or drop the files on the page | tap the screen |
| Forget the remembered ROMs and HI-SCORE | `F` | | |

**On the settings card:**

| | Keyboard | Gamepad | Mouse | Touch |
|---|---|---|---|---|
| Up | `↑`, `W` | d-pad up | | |
| Down (the next item) | `↓`, `S`, `Space` | d-pad down, A | FIRE | NEXT |
| Change the value; on ABOUT or CLOSE, choose it | `←` `→`, `A` `D` | d-pad `←` `→` | click the item's `<` or `>`, or the cabinet's `<` `>` | tap the item's `<` or `>`, or the `<` `>` buttons |
| Choose an item | | | click it | tap it |
| Close | `Tab` | B, Select | click CLOSE or the lock | tap CLOSE |
| Leave the About page | any of the card's keys | any of its buttons | click | tap, or any button |

Clicks and taps act when they lift; a press that opens or closes the card
does nothing more in the game.

## How it's made

How it works, and why, is in [docs/DESIGN.md](docs/DESIGN.md); what's done
and what may come is in [docs/ROADMAP.md](docs/ROADMAP.md). To work on the
code, see [CONTRIBUTING.md](CONTRIBUTING.md).

### Building the browser version

In the source (`git clone`, as for the desktop):

```sh
./scripts/build.sh                          # builds web/dist/
cd web/dist && python3 -m http.server 8080  # then open http://localhost:8080
```

## The Java version

The original emulator from 2010, written in Java, is in [`java/`](java/) and
tagged `java-2010`. It's kept for reference and no longer maintained.

## Credits

- **The sound** is ported from [MAME](https://www.mamedev.org/)'s emulation
  of the Space Invaders sound board, by K. Wilkins, Derrick Renaud, Zsolt
  Vasvari and the MAME team, and checked against MAME's own output.
- **The hardware details** (memory map, ports, timing) and the screen's
  colour overlay come from MAME's Midway 8080 driver and artwork.
- **The CPU tests** are Frank D. Cringle's exercisers, converted to the 8080
  by Ian Bartholomew.

## Licence

BSD 3-Clause, see [LICENSE](LICENSE). The sound code ported from MAME is
also BSD 3-Clause, with MAME's notice in
[internal/synth/LICENSE-MAME](internal/synth/LICENSE-MAME). The 8080
exercisers in `third_party/` are GPL v2 or later; they are test programs the
emulator runs, not part of its code. The Java version in `java/` is Apache
2.0. Details: [DESIGN §19](docs/DESIGN.md#19-credits-and-third-party-licences).

Space Invaders is a trademark of Taito; this project is not affiliated
with Taito or Midway.
