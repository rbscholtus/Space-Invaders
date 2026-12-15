# Contributing

These are the coding standards for the Go version of the Space Invaders
emulator. The design is described in [docs/DESIGN.md](docs/DESIGN.md); code
comments cite its sections as "DESIGN §N". The Java version in `java/` is
frozen: don't change it.

## Contents

- [Toolchain](#toolchain)
- [Linting](#linting)
- [Package rules](#package-rules)
- [Ebitengine rules](#ebitengine-rules)
- [Memory and performance](#memory-and-performance)
- [Code style](#code-style)
- [Tests](#tests)
- [Running tests](#running-tests)
- [Code and data from others](#code-and-data-from-others)
- [Assets](#assets)
- [Git](#git)

## Toolchain

- **Go 1.27**, latest patch release. `go.mod` declares that release (e.g.
  `go 1.27.5`) and has no separate `toolchain` line: this is an app that
  nothing imports, so its minimum Go and its build toolchain are the same.
  An older local Go downloads it (`GOTOOLCHAIN=auto`); CI's `setup-go`
  reads it from `go.mod`.
- **Ebitengine v2.10+**. Upgrades are their own PRs. No UI toolkit: menus and
  controls are our own widgets.
- **Dependencies:** as few as possible. Dependabot opens weekly update PRs.
  `govulncheck` runs in CI for the native and the WASM build; after changing
  dependencies, run `govulncheck ./...` and
  `GOOS=js GOARCH=wasm govulncheck ./...` locally.
- **golangci-lint v2.** The config is in `.golangci.yml`.
- **Node LTS** only for the Playwright browser tests in `e2e/` and the
  WebAssembly tests (`scripts/test-wasm.sh`). No JavaScript
  in the app, apart from the small loader page.

## Linting

- **All linters on, minus a short list.** The config enables everything
  (`linters.default: all`) and disables only the very noisy or opinionated
  ones, as listed in `.golangci.yml`.
- **Disabling a linter for the whole project needs a one-line reason**, as a
  comment next to it in `.golangci.yml`.
- **`//nolint` must name the linter and give a reason:**
  `//nolint:gosec // G115: the 8080 bus is 16 bits; truncation is intended`.
  A bare `//nolint` is not allowed.
- **Lint must pass in CI** for both `GOOS=js GOARCH=wasm` and the native
  build. Run `golangci-lint run` before pushing.
- **Formatting:** `gofumpt` + `goimports` (through golangci-lint formatters).
  Kage files (`*.kage`) follow gofmt layout.

## Package rules

Go code lives in `cmd/` (programs) and `internal/` (packages). The only other
Go file is `assets/assets.go`, which embeds the data around it (DESIGN §5).

- **The core: `internal/i8080/`, `internal/invaders/`, `internal/cpm/`,
  `internal/synth/`:**
  - Standard library only, and no `reflect` (keeps them TinyGo-friendly).
  - No `syscall/js`, `time`, `math/rand` global state, `os` or other I/O.
  - They never read the clock. They advance only through `Step`, `Run`,
    `RunFrame` and `Render`.
  - `i8080` and `synth` import nothing from this module.
- **`internal/romset/`:** standard library only (`archive/zip`,
  `hash/crc32`, `crypto/sha1`); no Ebitengine, no `syscall/js`.
- **`internal/platform/`:** the only package with `syscall/js` and
  `net/http`. Every file that uses `syscall/js` is build-tagged
  `//go:build js && wasm` and has a `!(js && wasm)` stub, so native builds
  and tests work.
- **`internal/app/`:** Ebitengine. Keeps emulation out: it calls into
  `invaders`, `synth`, `romset` and `platform`.
- **`internal/testrig/`:** test helpers only, never imported by production
  code.
- **`cmd/`:** entry points and developer tools. Tools may use the file
  system.
- **`assets/`:** the files compiled into the app, and `assets.go`, which only
  embeds them (standard library only).

## Ebitengine rules

- **No `ebitenutil`.** It imports `net/http`, about 1.7 MB gzip in the WASM
  build; depguard forbids it. Draw text with our own font.
- **Never block `Update` or `Draw`.** Storage and file-picker work runs in
  goroutines and reports back on channels that `Update` polls without
  blocking (`select` with `default`).
- **No image or shader creation per frame.** Create `ebiten.Image`s and
  shaders at start-up or on resize, then reuse them.
- **Reuse draw options and uniforms.** Keep `DrawImageOptions`,
  `DrawRectShaderOptions` and their `Uniforms` maps as fields; update values
  in place.
- **Kage:** use `//kage:unit pixels`. Work in source coordinates
  (`srcPos - imageSrc0Origin()`), not `imageDstSize()`, which is the whole
  destination image. Read every source at Src0's positions:
  `imageSrc1At(p)`, not `imageSrc1Origin() + …`. Ebitengine moves the
  position to Src1 itself, so adding Src1's origin reads outside it. That
  made the first CRT picture black.
- **HiDPI:** `Layout` returns real pixels (outside size × device scale
  factor). Sizes and fonts are scaled by the same factor, never hard-coded in
  CSS pixels.
- **Widgets:** keep layout and state in plain types that tests can drive
  without Ebitengine; only the drawing touches it.

## Memory and performance

- **Keep allocations in the per-frame path few, without making the code
  awkward.** The per-frame path is `RunFrame`, every instruction, the
  sound-event list, synth rendering, the video RAM → texture copy and shader
  uniform updates. Prefer the plain, readable version. Optimise later, when a
  benchmark or profile shows the need (DESIGN §16).
- **Sensible defaults in hot code:** preallocate buffers (video, audio,
  sound events, trace) once and reuse them; no closures per instruction.
- **`sync.Pool` is not used.** Add one only when a profile shows repeated
  allocations that can't be preallocated, and include benchmark results in
  the PR.
- **Avoid `fmt`, `reflect` and growing strings in hot code.** Disassembly,
  trace formatting and on-screen text are built only when they change.
- **PRs that touch `i8080`, `invaders`, `synth` or `app/crt`** include
  `benchstat` output against `main` if they could affect speed.

## Code style

- **Names:** follow Effective Go and the Go Code Review Comments. Opcode
  handlers are named after the instruction, e.g. `opMOV`, `opDAA`, `opLXI`.
  Port and bit names follow DESIGN §7 (`portIn1`, `in1Coin`, `out3UFO`).
- **Errors:** wrap with `%w` and context. Sentinel errors for conditions
  callers check (`ErrMissingROM`, `ErrCRCMismatch`, `ErrNotAROMSet`). Never
  `panic` on bad ROM input or bad files.
- **Comments:** every exported identifier has a doc comment. Hardware facts
  cite their source (Intel manual page, MAME driver, schematic sheet), or the
  DESIGN section that does.
- **Constants:** no unexplained numbers. Memory addresses, ports, bits, clock
  rates and synth parameters are named. Cabinet layout positions come from
  `cabinet.json`, not code.

## Tests

- **Every opcode has table-driven tests** for its result, flags and cycles.
  Every bug in DESIGN §3 has a test.
- **Unit tests** use the package itself (`package i8080`); conformance tests
  (exercisers, board, golden frames) use the `_test` package and only the
  exported API (DESIGN §5).
- **Exercisers:** `8080PRE` and `8080EXM` output is compared with golden
  text. `-short` skips `8080EXM`.
- **Golden frames need your own ROMs** (`roms/invaders.zip` or
  `INVADERS_ROMS`) and skip without them. CI doesn't run them; run them
  locally before a PR that touches `i8080`, `invaders` or video.
- **Goldens:** `go test ./internal/<pkg> -update` regenerates goldens (the
  package before the flag); regenerated ones
  must be checked in the PR (by eye for frames, by ear for audio). Never
  weaken a golden to make a test pass.
- **Deterministic:** seeded noise, frame counts instead of time, no network
  in `go test`.
- **Hand-written 8080 test programs:** keep code blocks clear of the `RST`
  vectors (`0x00`, `0x08`, `0x10`, ...): start with `JMP` past them. Code in
  a map literal is copied in random order, so an overlap passes or fails at
  random.
- **Driving the real game:** measure how long the game takes before
  assuming (DESIGN §7.6); log its RAM state while writing a script, and
  make the test check that the script reaches what it means to cover.
- **Sound references (DESIGN §14.5):** with MAME installed and your ROMs,
  `scripts/mame-reference.sh` records each sequence in
  `internal/synth/testdata/reference/sequences.txt` (and
  `scripts/mame-reference.sh session` the golden session), then
  `go run ./cmd/soundref` measures them into the committed `.json` files.
  The WAVs stay local. A changed measurement must be explained in the PR.
- **Comparing with MAME:** check its timing before trusting a comparison:
  when its Lua callback runs, when inputs take effect, where its screen
  starts (DESIGN §14.5). Measure, as the RAM checksums in M3 did, rather
  than assume.
- **`testing.AllocsPerRun`** panics in parallel tests: don't call
  `t.Parallel()` in those (`//nolint:paralleltest` with the reason).
- **Browser tests** (`e2e/`, Playwright): allow for software rendering in CI.
  Read the app's published state (`window.invadersState`) and poll it
  (`expect.poll`) rather than comparing pixels or sleeping. Ebitengine
  reads its input once per frame, and frames can be slow, so a press or a
  gap between two shorter than a frame goes unseen: wait for frames
  (`inputRead` in `app.ts`, and `pressKey`, `click` and `tap`, which use
  it), never for a time. Import `test` from `./app`, which counts them.
  A Mac that sleeps mid-run (on battery) stretches wall-clock times, so
  don't measure speed from such a run.
- **Coverage:** `internal/i8080/` aims for 95%+ line coverage. Coverage is
  reported in CI (`-coverpkg=./...`), not enforced.
- **Before pushing:** `go test ./...` and `go test -race -short ./...`
  (native), the WASM build, and the native build all pass. 8080EXM is
  skipped under `-short`, because it takes many minutes with `-race`.

## Running tests

All from the repository root. "ROMs" means your own set in
`roms/invaders.zip` or `INVADERS_ROMS`; "MAME" means MAME installed and the
recordings made with `scripts/mame-reference.sh`. Tests that need either
skip without it, so CI runs the rest. The package goes before a test's own
flags (`-update`, `-listen`).

| What | Command | Needs |
|---|---|---|
| Everything (as before a push) | `go test ./...` | — (ROM and MAME tests skip) |
| Quick | `go test -short ./...` | — (skips 8080EXM, ~30 s) |
| Race detector (as CI) | `go test -race -short ./...` | — |
| CPU exercisers | `go test ./internal/cpm -run Test8080 -v` | — |
| ROM smoke tests, golden frames, game sound | `go test ./internal/invaders ./internal/app/sound -v` | ROMs |
| Sound against MAME (measurements; waveforms with the recordings) | `go test ./internal/synth -run TestAgainstMAME -v` | — (waveforms: MAME) |
| Whole session against MAME | `go test ./internal/synth -run TestSessionAgainstMAME -v` | ROMs, MAME (`session`) |
| Listen: our sounds next to MAME's | `go test ./internal/synth -run TestListen -listen`, then compare `internal/synth/testdata/listen/*.wav` with `internal/synth/testdata/reference/wav/*.wav` | — (MAME's: MAME) |
| Benchmarks | `go test -run NONE -bench . ./internal/...` | — |
| Coverage | `go test -coverpkg=./... -coverprofile=coverage.out ./... && go tool cover -func=coverage.out` | — |
| Lint | `golangci-lint run && GOOS=js GOARCH=wasm golangci-lint run` | — |
| The tests as WebAssembly, under Node (as CI) | `./scripts/test-wasm.sh` (add `-short` to skip 8080EXM, ~3 min) | Node |
| Browser tests (once: `cd e2e && npm ci && npx playwright install chromium`) | `./scripts/build.sh && (cd e2e && npx playwright test)` | — (the ROM test: ROMs) |
| The browser version by hand | `./scripts/build.sh && (cd web/dist && python3 -m http.server 8080)`, then <http://localhost:8080> (`?volume=0`…`100`) | — |

Regenerating goldens and references (check the result before committing,
DESIGN §15):

| What | Command |
|---|---|
| Golden frames (pictures in `testdata/golden/png/`) | `go test ./internal/invaders -run TestGoldenSession -update` |
| Disassembly | `go test ./internal/i8080 -run TestDisassembleGolden -update` |
| Exerciser output | `go test ./internal/cpm -run Test8080 -update` |
| MAME sound recordings, then their measurements | `scripts/mame-reference.sh`, then `go run ./cmd/soundref` |
| MAME session recording | `scripts/mame-reference.sh session` |

Tools: `go run ./cmd/cputest third_party/8080-exercisers/8080EXM.COM` runs
an exerciser; `go run ./cmd/trace -n 100 FILE.COM` traces one instruction
per line.

## Code and data from others

- **Ported or copied code keeps its licence notice** and is listed in
  DESIGN §19: a `LICENSE-<SOURCE>` file in the package (like
  `internal/synth/LICENSE-MAME`) and a "Ported from …" comment in each file
  naming the original file and function.
- **Only licences compatible with BSD-3** for code we compile in (BSD, MIT,
  Apache 2.0, CC0, ...). GPL material is only ever data the emulator loads
  (the exercisers in `third_party/`), never linked.
- **Facts** (hardware behaviour, component values) are cited where they're
  used, with the source (DESIGN §18).

## Assets

- **Every asset has a recorded origin and licence** in `assets/LICENSES.md`:
  generator, model and prompt for art, licence for fonts, source and licence
  for the exercisers.
- **Original art only** (DESIGN §12). Fonts: OFL or similarly free licences.
- **Never commit ROMs** or pictures made from them.

## Git

- **Branches:** short-lived branches off `main`. PRs need green CI.
- **Merging:** normal merge commits, not squash, so stacked PRs (a branch
  based on another PR's branch) merge cleanly: merge the bottom one, set
  the next one's base to `main`, merge it. Delete merged branches.
- **Reference material** (manuals, screenshots) may be kept in `docs/` for
  local use; `docs/*.pdf` and `docs/*.png` are git-ignored, as they're
  usually copyrighted.
- **Commit messages:** Conventional Commits, e.g. `feat(i8080): add DAA`,
  `fix(invaders): mirror RAM above 0x4000`, `test: ...`, `perf: ...`.
