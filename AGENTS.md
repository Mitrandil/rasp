# AGENTS.md — rasp

Project-level instructions for agents working on this repository.

## Project

`rasp` is a terminal viewer for the OmGTU class schedule. It is a single Go
binary with an interactive Bubble Tea TUI and a non-interactive `--dump`
mode. Data comes from the public API at `https://rasp.omgtu.ru/api`; there is
no database, cache, or server component.

## Commands

```sh
gofmt -w .              # format
go build -o rasp .      # build the binary
go vet ./...            # static checks
go test ./...           # unit tests
```

Run all four before finishing a change. The binary `rasp` is gitignored; do
not commit it.

## Code rules

- Prefer the standard library. The only allowed external dependencies are
  `github.com/charmbracelet/{bubbletea,lipgloss,bubbles}` and their transitive
  deps. Do not add new modules without a clear reason.
- Keep `api.go` types aligned 1:1 with the API JSON keys. Do not rename or
  normalize fields in `Lesson`/`SearchResult`.
- Dates are `time.Time` internally. The API date format is `2006.01.02`
  (`YYYY.MM.DD`); a schedule week is always Monday–Sunday.
- TUI styling goes through `lipgloss.NewStyle()` in `tui.go`. Do not write raw
  ANSI escape sequences.
- Bubble Tea `Update` must never block: network calls belong in `tea.Cmd`
  functions (`loadCmd`, `searchCmd`). Guard async results with the existing
  sequence counters (`loadSeq`, `searchSeq`).
- Keep the UI text in Russian; keep code, comments, and this file in English.

## Architecture

| File          | Responsibility                                                        |
| ------------- | --------------------------------------------------------------------- |
| `main.go`     | Flag parsing (`--dump`, `--week`, `--next`, `--prev`), TUI launch.     |
| `api.go`      | HTTP client, `Search`/`GroupSchedule`/`LecturerSchedule`, API structs. |
| `config.go`   | Load/save `os.UserConfigDir()/rasp/config.json`.                     |
| `tui.go`      | Bubble Tea model, states, rendering, key handling, styles.            |
| `tui_test.go` | Unit tests for rendering and week/width helpers.                      |

TUI states: `stateLoading`, `stateSchedule`, `stateSearch`, `stateError`.
First run without a config starts in `stateSearch`; the selected group or
lecturer is persisted to the config file.

## API notes

- Search: `GET /api/search?term=<q>&type=group|lecturer` →
  `[{id, label, description, type}]`. An empty `term` returns a default list.
- Schedule: `GET /api/schedule/group|lecturer/{id}?start=YYYY.MM.DD&finish=YYYY.MM.DD&lng=1`
  → array of `Lesson`. An empty body or `null` means "no classes" and must not
  be treated as an error.
- Group and lecturer ids are opaque and must be resolved through `/api/search`
  at runtime; do not hardcode concrete ids in code or tests.
- Key `Lesson` fields: `date`, `dayOfWeek`, `dayOfWeekString`, `beginLesson`,
  `endLesson`, `discipline`, `kindOfWork`, `auditorium`, `building`,
  `lecturer_title`, `subGroup`, `group`, `stream`, `typeOfContingent`
  (1 = subgroup, 2 = group, 3 = stream).
