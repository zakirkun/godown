# GoDown

A modern, interactive CLI download manager built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-blue)

## Features

- 🖥️ **Interactive TUI** - Beautiful terminal interface with real-time updates
- ⚡ **Async Downloads** - Multiple concurrent downloads with progress tracking
- 📋 **Clipboard Integration** - Paste folder path directly from clipboard
- 📊 **Progress Bars** - Visual progress with speed and status display
- ⌨️ **Keyboard Navigation** - Intuitive keybindings for all actions

## Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/godown.git
cd godown

# Build
go build -o godown.exe .

# Run
./godown.exe
```

## Usage

```bash
./godown
```

### Keybindings

| Key | Action |
|-----|--------|
| `Enter` | Start download from URL |
| `v` | Paste folder path from clipboard |
| `↑` / `k` | Move up in download list |
| `↓` / `j` | Move down in download list |
| `d` | Delete/remove download |
| `c` | Cancel active download |
| `q` | Quit application |

## Screenshot

```
⬇ GoDown - Download Manager
📁 Folder: C:\Users\Downloads

╭──────────────────────────────────────────────────────╮
│ URL: https://example.com/file.zip                    │
╰──────────────────────────────────────────────────────╯

Downloads
╭──────────────────────────────────────────────────────╮
│ ▶ file.zip        [████████░░░░] 65% • 2.3 MB/s     │
│ ✓ image.png       [████████████] Done • 1.2 MB      │
╰──────────────────────────────────────────────────────╯

Enter Download • v Paste Folder • ↑↓ Navigate • d Delete • q Quit
```

## Project Structure

```
godown/
├── main.go                    # Entry point
├── internal/
│   ├── downloader/
│   │   └── downloader.go      # Download engine
│   ├── tui/
│   │   ├── model.go           # TUI state
│   │   ├── update.go          # Event handling
│   │   ├── view.go            # UI rendering
│   │   └── styles.go          # Lipgloss styles
│   └── utils/
│       └── clipboard.go       # Clipboard utilities
├── go.mod
└── go.sum
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [clipboard](https://github.com/atotto/clipboard) - Clipboard access

## License

MIT License
