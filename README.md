# Writing Rules

A fast, polished writing-skills trainer for the terminal (and GUI). Quiz yourself on
punctuation, grammar, spelling, sentence structure, and writing best practices — with
timed exams, progress tracking, a full rules browser, and scored writing exercises.

---

## Features

| Feature | TUI (default) | GUI (`-gui`) |
|---|---|---|
| Practice mode (all topics) | ✓ | ✓ |
| Timed exams (3 formats) | ✓ | ✓ |
| Per-category progress stats | ✓ | ✓ |
| Rules browser (34 rules) | ✓ | ✓ |
| Scored writing exercises | ✓ | ✓ |
| Shared SQLite database | ✓ | ✓ |

**66 quiz questions** across 5 categories — randomly shuffled each session.  
**34 writing rules** with full explanations, annotated examples, tips, and at least one
scored exercise each.  
**3 exam formats** — Quick Quiz (10 q / 8 min), Standard (25 q / 18 min), Gauntlet (50 q / 30 min).  
**Persistent stats** — per-category accuracy, session history, day-streak tracking.

---

## Prerequisites

### All builds

| Requirement | Minimum | Notes |
|---|---|---|
| **Go toolchain** | 1.23.0 | Required by `go.mod`. Download from [go.dev](https://go.dev/dl/) or `sudo pacman -S go` |
| **GCC or Clang** | any recent | CGO is required because Fyne (the GUI library) links against OpenGL and GLFW. Even if you only use the TUI, the GUI code is compiled in the same binary. |
| **Internet access** | — | First build downloads module dependencies (`go mod download`). After that, offline builds work. |

### GUI (`-gui` flag) — additional system libraries

The GUI uses [Fyne v2](https://fyne.io) which requires OpenGL and X11 (or Wayland + EGL).
These are runtime *and* compile-time dependencies.

**Arch / Archcraft Linux:**
```bash
sudo pacman -S base-devel mesa libx11 libxrandr libxcursor libxinerama libxi \
               libxxf86vm xorg-server-devel
```

**Ubuntu / Debian:**
```bash
sudo apt install build-essential libgl1-mesa-dev libx11-dev libxrandr-dev \
                 libxcursor-dev libxinerama-dev libxi-dev
```

**Fedora / RHEL:**
```bash
sudo dnf install gcc mesa-libGL-devel libX11-devel libXrandr-devel \
                 libXcursor-devel libXinerama-devel libXi-devel
```

**macOS:**
- Xcode Command Line Tools: `xcode-select --install`
- No extra packages needed; macOS provides Metal/OpenGL and AppKit.

**Windows:**
- MinGW-w64 (GCC for Windows) via [MSYS2](https://www.msys2.org/): `pacman -S mingw-w64-x86_64-gcc`
- No extra OpenGL packages needed; Windows ships DirectX/OpenGL drivers with GPU drivers.

### TUI only — no GUI

If you never plan to use `-gui`, you can strip the Fyne dependency by moving `gui.go`
out of the build. The remaining code (bubbles + bubbletea + modernc/sqlite) is **pure Go**
and requires **no CGO, no system libraries**. Just:

```bash
CGO_ENABLED=0 go build -tags nogui .   # requires removing gui.go first
```

As shipped, the combined binary always requires CGO.

---

## Building

```bash
# 1. Clone (or extract) the source
git clone <repo-url> WritingRules
cd WritingRules

# 2. Download dependencies (first time only, requires internet)
go mod download

# 3. Build
go build -o writerules .

# 4. Optional: install to $GOPATH/bin
go install .
```

The resulting binary is `./writerules` (or `writerules.exe` on Windows).
It is fully self-contained — all question data and rule text is embedded in the binary.
The only external file it creates is the SQLite database (see [Database](#database)).

### Cross-compilation note

Because CGO is required, cross-compilation needs a cross-toolchain.
Native builds (build OS = target OS) are recommended.

---

## Running

### Terminal UI (default)

```bash
./writerules
```

Requires a UTF-8 terminal with at least 256-color support.  
Works in any modern terminal emulator (Alacritty, Kitty, foot, WezTerm, GNOME Terminal,
iTerm2, Windows Terminal, etc.).  
**Minimum recommended terminal size:** 80 × 24.

### Graphical UI

```bash
./writerules -gui
```

Opens a native desktop window (X11 on Linux, AppKit on macOS, Win32 on Windows).
Requires a running display server. In a headless environment, set `DISPLAY` or
`WAYLAND_DISPLAY` appropriately, or use Xvfb for testing.

Both modes share the same database file, so stats and sessions are combined.

---

## TUI Keyboard Reference

### Global

| Key | Action |
|---|---|
| `Ctrl+C` | Quit immediately |

### Main Menu

| Key | Action |
|---|---|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `1` – `4` | Jump to item directly |
| `Enter` / `Space` | Activate selection |
| `Q` | Quit |

### Practice / Exam Quiz

| Key | Action |
|---|---|
| `A`–`D` / `1`–`4` | Select answer option |
| `↑` / `k` / `↓` / `j` | Navigate options |
| `Enter` | Confirm selected answer |
| `N` / `Enter` | Next question (after feedback) |
| `R` | Retry same quiz (on results screen) |
| `M` / `Esc` | Return to main menu |

### Rules Browser

| Key | Action |
|---|---|
| `↑` / `k` / `↓` / `j` | Navigate lists |
| `Enter` | Open selected rule |
| `P` | Start practice exercise |
| `↑` / `↓` / `PgUp` / `PgDn` | Scroll rule detail |
| `Esc` / `Q` | Back |

### Writing Exercise (Practice)

| Key | Action |
|---|---|
| `Ctrl+S` / `Ctrl+E` | Submit answer for evaluation |
| `Esc` | Back to rule detail |
| `R` | Retry current exercise (on eval screen) |
| `N` | Next exercise (on eval screen) |

---

## Database

Progress is stored in a SQLite database at:

```
~/.writerules.db
```

Two tables are created automatically on first run:

| Table | Contents |
|---|---|
| `sessions` | One row per completed practice or exam session |
| `answers` | One row per answered question, linked to its session |

The database is created with `modernc.org/sqlite` — a pure Go SQLite implementation
that requires no system `libsqlite3`. The file is a standard SQLite 3 database and can
be opened with any SQLite tool (`sqlite3`, DB Browser for SQLite, etc.).

To reset all progress:
```bash
rm ~/.writerules.db
```

---

## Project Structure

```
WritingRules/
├── main.go          # Bubble Tea TUI: all screens, keyboard handling, layout
├── gui.go           # Fyne GUI: all screens, timer goroutine, dialogs
├── rules.go         # 34 writing rules, exercises, evaluation engine
├── questions.go     # 66 multiple-choice questions
├── database.go      # SQLite open/migrate/save/load
├── styles.go        # Lip Gloss color palette, shared styles, helpers
├── go.mod
└── go.sum
```

---

## Dependencies

| Package | Purpose |
|---|---|
| `github.com/charmbracelet/bubbletea` | Elm-inspired TUI framework |
| `github.com/charmbracelet/bubbles` | Textarea, viewport, progress bar widgets |
| `github.com/charmbracelet/lipgloss` | Terminal color/layout styling |
| `fyne.io/fyne/v2` | Cross-platform GUI framework |
| `modernc.org/sqlite` | Pure Go SQLite (no CGO for the database) |

---

## Categories

| # | Category | Quiz Questions | Rules |
|---|---|---|---|
| 1 | Punctuation | 15 | 8 |
| 2 | Grammar | 15 | 8 |
| 3 | Spelling | 12 | 6 |
| 4 | Sentence Structure | 12 | 6 |
| 5 | Writing Best Practices | 12 | 6 |
| — | **Total** | **66** | **34** |
