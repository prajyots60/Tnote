<p align="center">
  <h1 align="center">📝 tnote</h1>
  <p align="center">
    <strong>A beautiful, minimalist terminal note-taking application built with Go</strong>
  </p>
  <p align="center">
    <a href="#features">Features</a> •
    <a href="#installation">Installation</a> •
    <a href="#usage">Usage</a> •
    <a href="#architecture">Architecture</a> •
    <a href="#contributing">Contributing</a>
  </p>
</p>

---

## ✨ Overview

**tnote** is a fast, elegant terminal-based note-taking application written in Go. It leverages the powerful [Bubble Tea](https://github.com/charmbracelet/bubbletea) framework to deliver a smooth, interactive TUI (Terminal User Interface) experience. With tnote, you can create, edit, list, and delete markdown notes directly from your terminal—no GUI required.

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Version">
  <img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License">
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-blue?style=for-the-badge" alt="Platform">
</p>

## 🚀 Features

- **📝 Create Notes** — Quickly create new markdown notes with custom titles
- **✏️ Edit Notes** — Full-featured text editor with intuitive controls
- **📋 List Notes** — Browse all your notes with last-modified timestamps
- **🗑️ Delete Notes** — Remove notes you no longer need
- **🔍 Fuzzy Search** — Filter through your notes with built-in fuzzy search
- **💾 Auto-Save Location** — Notes are stored in `~/.tnote/` for easy access
- **🎨 Beautiful UI** — Styled with [Lip Gloss](https://github.com/charmbracelet/lipgloss) for a modern look
- **⚡ Lightning Fast** — Written in Go for maximum performance
- **🖥️ Cross-Platform** — Works on Linux, macOS, and Windows

## 📦 Installation

### Prerequisites

- Go 1.25 or higher

### From Source

```bash
# Clone the repository
git clone https://github.com/prajyots60/tnote.git

# Navigate to the project directory
cd tnote

# Build the application
make build

# Or build manually
go build -o tnote ./cmd/tnote
```

### Install Globally

```bash
# Install directly using Go
go install github.com/prajyots60/tnote/cmd/tnote@latest
```

## 🎮 Usage

### Starting tnote

```bash
# Run the application
./tnote

# Or if installed globally
tnote
```

### Keyboard Shortcuts

| Shortcut | Action |
|----------|--------|
| `Ctrl+N` | Create a new note |
| `Ctrl+S` | Save the current note |
| `Ctrl+L` | List all notes |
| `Ctrl+D` | Delete selected note |
| `Enter`  | Open selected note / Confirm title |
| `Esc`    | Go back / Cancel |
| `Ctrl+C` or `q` | Quit the application |

### Workflow

1. **Create a Note**: Press `Ctrl+N`, enter a title, and press `Enter`
2. **Write Content**: Start typing your note content in the editor
3. **Save**: Press `Ctrl+S` to save your note
4. **Browse Notes**: Press `Ctrl+L` to see all your notes
5. **Open a Note**: Select a note from the list and press `Enter`
6. **Delete a Note**: In the list view, select a note and press `Ctrl+D`

### Note Storage

All notes are stored as markdown files in:
```
~/.tnote/
```

## 🏗️ Architecture

tnote follows a clean, modular architecture based on the **Elm Architecture** pattern (Model-View-Update), which is the foundation of Bubble Tea applications.

```
tnote/
├── cmd/
│   └── tnote/
│       └── main.go          # Application entry point
├── internal/
│   ├── app/
│   │   ├── init.go          # Model initialization
│   │   ├── model.go         # Application state definition
│   │   ├── update.go        # State update logic & event handling
│   │   └── view.go          # UI rendering
│   ├── config/
│   │   └── paths.go         # Configuration & path management
│   ├── notes/
│   │   ├── list.go          # Note listing functionality
│   │   ├── note.go          # Note data structure
│   │   └── vault.go         # Note storage management
│   └── ui/
│       └── styles.go        # Lip Gloss styling definitions
├── go.mod
├── go.sum
└── makefile
```

### Component Breakdown

| Component | Description |
|-----------|-------------|
| **cmd/tnote** | Entry point that initializes and starts the Bubble Tea program |
| **internal/app** | Core application logic following the MVU pattern |
| **internal/config** | Manages application configuration and file paths |
| **internal/notes** | Handles note CRUD operations and storage |
| **internal/ui** | Contains all styling and theming using Lip Gloss |

### Tech Stack

- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** — TUI framework based on The Elm Architecture
- **[Bubbles](https://github.com/charmbracelet/bubbles)** — Pre-built components (text input, textarea, list)
- **[Lip Gloss](https://github.com/charmbracelet/lipgloss)** — Style definitions for terminal layouts

### Data Flow

```
┌─────────────────────────────────────────────────────────┐
│                         User                            │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                    Keyboard Event                       │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                   Update (update.go)                    │
│         • Process key events                            │
│         • Modify model state                            │
│         • Trigger file operations                       │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                    Model (model.go)                     │
│         • TitleInput: Note title input                  │
│         • TextArea: Note content editor                 │
│         • NoteList: List of all notes                   │
│         • CurrentFile: Active file handle               │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                    View (view.go)                       │
│         • Render header                                 │
│         • Render current screen                         │
│         • Render help text                              │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                       Terminal                          │
└─────────────────────────────────────────────────────────┘
```

## 🛠️ Development

### Building

```bash
# Build the binary
make build

# Run the application
make run

# Clean build artifacts
make clean
```

### Project Structure Guidelines

- **`cmd/`** — Application entry points
- **`internal/`** — Private application code (not importable by other projects)
- **`pkg/`** — Public library code (if needed in the future)

## 🤝 Contributing

Contributions are welcome! Here's how you can help:

1. **Fork** the repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Commit** your changes (`git commit -m 'Add amazing feature'`)
4. **Push** to the branch (`git push origin feature/amazing-feature`)
5. **Open** a Pull Request

### Ideas for Contribution

- [ ] Note search functionality
- [ ] Markdown preview
- [ ] Note categories/tags
- [ ] Export notes to different formats
- [ ] Cloud sync support
- [ ] Vim keybindings mode
- [ ] Syntax highlighting for code blocks

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Charm](https://charm.sh/) for the amazing TUI libraries
- The Go community for continuous inspiration

---

<p align="center">
  Made with ❤️ by <a href="https://github.com/prajyots60">prajyots60</a>
</p>
