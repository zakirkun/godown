package tui

import (
	"godown/internal/downloader"
	"godown/internal/utils"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Update handles all TUI events
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "enter":
			url := strings.TrimSpace(m.input.Value())
			if url != "" {
				download := m.manager.AddDownload(url)
				m.downloads = m.manager.GetAllDownloads()
				m.manager.StartDownload(download.ID, m.progressChan, m.completeChan)
				m.input.SetValue("")
				m.message = "Download started: " + download.Filename
				m.messageIsErr = false
			}

		case "v", "ctrl+v":
			folder, err := utils.GetFolderFromClipboard()
			if err == nil {
				m.manager.SetFolder(folder)
				m.message = "Folder set: " + folder
				m.messageIsErr = false
			} else {
				m.message = "No valid folder path in clipboard"
				m.messageIsErr = true
			}

		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}

		case "down", "j":
			if m.selected < len(m.downloads)-1 {
				m.selected++
			}

		case "d", "delete":
			if len(m.downloads) > 0 && m.selected < len(m.downloads) {
				download := m.downloads[m.selected]
				m.manager.RemoveDownload(download.ID)
				m.downloads = m.manager.GetAllDownloads()
				if m.selected >= len(m.downloads) && m.selected > 0 {
					m.selected--
				}
				m.message = "Download removed"
				m.messageIsErr = false
			}

		case "c":
			if len(m.downloads) > 0 && m.selected < len(m.downloads) {
				download := m.downloads[m.selected]
				if download.Status == downloader.StatusDownloading {
					m.manager.CancelDownload(download.ID)
					m.message = "Download cancelled"
					m.messageIsErr = false
				}
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.Width = msg.Width - 20
		if m.input.Width < 30 {
			m.input.Width = 30
		}

	case downloader.ProgressMsg:
		// Update download progress
		for _, d := range m.downloads {
			if d.ID == msg.ID {
				d.Progress = msg.Progress
				d.Downloaded = msg.Downloaded
				d.TotalSize = msg.TotalSize
				d.Speed = msg.Speed
				break
			}
		}
		cmds = append(cmds, m.listenForProgress())

	case downloader.CompleteMsg:
		// Update download status
		for _, d := range m.downloads {
			if d.ID == msg.ID {
				if msg.Error != nil {
					d.Status = downloader.StatusError
					d.Error = msg.Error
					m.message = "Download failed: " + msg.Error.Error()
					m.messageIsErr = true
				} else {
					d.Status = downloader.StatusCompleted
					d.Progress = 1.0
					m.message = "Download completed: " + d.Filename
					m.messageIsErr = false
				}
				break
			}
		}
		cmds = append(cmds, m.listenForComplete())
	}

	// Update text input
	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}
