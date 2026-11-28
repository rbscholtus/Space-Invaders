# Space Invaders emulator

An emulator of the 1978 Space Invaders arcade machine (the Midway 8080
board), being rewritten in Go so that it runs **in your browser, with nothing
to install**, and on the desktop. It looks like an upright arcade cabinet
(our own art, in the style of Midway's), with the CRT's glow, the coloured
screen overlay and the moon backdrop; on small screens, simply the screen.

> **Status:** playable, with sound, in the browser and on the desktop, in its
> cabinet, with the keyboard, the mouse, touch or a gamepad, and settings. The plan is in
> [docs/DESIGN.md](docs/DESIGN.md) and the milestones in
> [docs/ROADMAP.md](docs/ROADMAP.md).

## Playing it in the browser

Open **<https://rbscholtus.github.io/Space-Invaders/>** in a current
Chrome, Firefox, Edge or Safari, and drop your `invaders.zip` on the page
(or press `O` to pick it). It's remembered for your next visit; `F` forgets
it. Nothing is uploaded: the ROMs stay in your browser. On a phone or
tablet, tap the screen to pick the file.

## Playing it on the desktop

You need [Go](https://go.dev/dl/) 1.27 and your own ROMs (below). On Linux,
Ebitengine also needs a few system packages (see its install guide).

```sh
go run ./cmd/invaders -roms path/to/invaders.zip
```

`-roms` also takes a folder with the four files. Without it, the emulator
uses `roms/invaders.zip` if it's there, or the set you loaded last time, or
asks for one: drop it on the window.

## Options

Press `S` (or click the coin door's lock, or double-click the marquee) for
the settings: lives, the bonus life, the view, the volume and the sound,
and About. They're remembered. You can also give them at start, on the
desktop as flags and in the browser in the address (for example
`?lives=5&bonus1000`):

| Flag | In the browser | |
|---|---|---|
| `-lives 3`…`6` | `?lives=3`…`6` | Lives per game (default 3) |
| `-bonus1000` | `?bonus1000` | The bonus life at 1000 points, not 1500 |
| `-volume 0`…`100` | `?volume=0`…`100` | The volume (default 50) |
| `-view auto`, `cabinet`, `screen` | `?view=` | The cabinet, or the picture alone (default: by the window's size) |
| `-shader crt`, `clean` | `?shader=` | The CRT monitor, or the plain picture |
| `-targets` | `?targets` | Outline where the controls answer (`F3`) |
| `-roms` *file or folder* | | Your ROMs (desktop) |

## ROMs

The game's ROMs are copyrighted, so this project doesn't include or download
them. You'll need your own copy of the MAME `invaders` ROM set
(`invaders.zip`, or the files `invaders.h`, `.g`, `.f` and `.e`; renamed
files are recognised by their contents). Without ROMs, the screen says how
to load them and lists the controls.

Your HI-SCORE is remembered too, in the browser and on the desktop, until
you press `F`.

## Controls

| Key | |
|---|---|
| `5` or `C` | Insert coin |
| `1` / `2` | 1 or 2 player start |
| `←` `→` (or `A` `D`) | Move |
| `Space` (or `↑`, `W`) | Fire |
| `P` | Pause (also when the window isn't in front) |
| `M` | Mute |
| `-` / `=` | Volume down / up |
| `O` | Open your ROM files (browser, on the ROM screen) |
| `F` | Forget the remembered ROMs and HI-SCORE |
| `V` | The cabinet, or the picture alone (remembered) |
| `S` | Settings, and About |
| Cmd/Ctrl `+` `−`, scrolling | Zoom in and out; Cmd/Ctrl `0` goes back |

**Mouse and touch:** press the cabinet's buttons. Click the instruction
plate on the control panel to insert a coin (double-tap it on a touch
screen), and double-click or double-tap anywhere else to get back to the
usual view. Pinch to zoom: zoomed in past the
cabinet's buttons, a phone shows the picture with big touch buttons.

**Gamepads:** the d-pad or stick to move, A to fire, Select for a coin,
Start for one player and Y for two.

## The Java version

The original emulator from 2010, written in Java, is in [`java/`](java/) and
tagged `java-2010`. It's kept for reference and no longer maintained.

## Building the browser version

```sh
./scripts/build.sh                          # builds web/dist/
cd web/dist && python3 -m http.server 8080  # then open http://localhost:8080
```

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
