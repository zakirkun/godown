package tui

import (
	"godown/internal/downloader"
	"godown/internal/utils"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Model represents the TUI state
type Model struct {
	input        textinput.Model
	downloads    []*downloader.Download
	manager      *downloader.Manager
	selected     int
	width        int
	height       int
	message      string
	messageIsErr bool
	progressChan chan downloader.ProgressMsg
	completeChan chan downloader.CompleteMsg
}

// NewModel creates a new TUI model
func NewModel() Model {
	ti := textinput.New()
	ti.Placeholder = "Enter URL to download..."
	ti.Focus()
	ti.CharLimit = 500
	ti.Width = 60

	folder := utils.GetDefaultDownloadFolder()
	manager := downloader.NewManager(folder)

	progressChan := make(chan downloader.ProgressMsg, 100)
	completeChan := make(chan downloader.CompleteMsg, 100)

	return Model{
		input:        ti,
		manager:      manager,
		selected:     0,
		progressChan: progressChan,
		completeChan: completeChan,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		m.listenForProgress(),
		m.listenForComplete(),
	)
}

// listenForProgress creates a command that listens for progress updates
func (m Model) listenForProgress() tea.Cmd {
	return func() tea.Msg {
		return <-m.progressChan
	}
}

// listenForComplete creates a command that listens for completion messages
func (m Model) listenForComplete() tea.Cmd {
	return func() tea.Msg {
		return <-m.completeChan
	}
}
