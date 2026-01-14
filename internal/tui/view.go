package tui

import (
	"fmt"
	"godown/internal/downloader"
	"strings"
)

// View renders the TUI
func (m Model) View() string {
	var b strings.Builder

	// Title
	b.WriteString(TitleStyle.Render("⬇ GoDown - Download Manager"))
	b.WriteString("\n")

	// Folder path
	folder := m.manager.GetFolder()
	b.WriteString(FolderStyle.Render("📁 Folder: " + folder))
	b.WriteString("\n")

	// Input box
	inputBox := InputStyle.Render(
		InputPromptStyle.Render("URL: ") + m.input.View(),
	)
	b.WriteString(inputBox)
	b.WriteString("\n")

	// Message (if any)
	if m.message != "" {
		if m.messageIsErr {
			b.WriteString(ErrorMessageStyle.Render("⚠ " + m.message))
		} else {
			b.WriteString(SuccessMessageStyle.Render("✓ " + m.message))
		}
		b.WriteString("\n")
	}

	// Downloads section
	b.WriteString(SectionStyle.Render("Downloads"))
	b.WriteString("\n")

	if len(m.downloads) == 0 {
		b.WriteString(HelpStyle.Render("  No downloads yet. Enter a URL above to start."))
		b.WriteString("\n")
	} else {
		// Download list
		downloadList := m.renderDownloadList()
		b.WriteString(ListBoxStyle.Render(downloadList))
		b.WriteString("\n")
	}

	// Help footer
	b.WriteString("\n")
	b.WriteString(m.renderHelp())

	return b.String()
}

func (m Model) renderDownloadList() string {
	var lines []string

	for i, d := range m.downloads {
		line := m.renderDownloadItem(d, i == m.selected)
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderDownloadItem(d *downloader.Download, selected bool) string {
	// Status icon
	icon := StatusIcon(
		d.Status == downloader.StatusDownloading,
		d.Status == downloader.StatusCompleted,
		d.Status == downloader.StatusError,
	)

	// Filename (truncate if too long)
	filename := d.Filename
	maxNameLen := 25
	if len(filename) > maxNameLen {
		filename = filename[:maxNameLen-3] + "..."
	}
	filename = fmt.Sprintf("%-25s", filename)

	// Progress bar
	progressBar := RenderProgressBar(d.Progress, 15)

	// Progress percentage
	percentage := fmt.Sprintf("%3.0f%%", d.Progress*100)

	// Speed or status
	var extra string
	switch d.Status {
	case downloader.StatusDownloading:
		extra = SpeedStyle.Render(downloader.FormatSpeed(d.Speed))
	case downloader.StatusCompleted:
		extra = StatusCompletedStyle.Render("Done")
		if d.TotalSize > 0 {
			extra += " • " + SpeedStyle.Render(downloader.FormatSize(d.TotalSize))
		}
	case downloader.StatusError:
		errMsg := "Error"
		if d.Error != nil {
			errMsg = d.Error.Error()
			if len(errMsg) > 20 {
				errMsg = errMsg[:20] + "..."
			}
		}
		extra = StatusErrorStyle.Render(errMsg)
	case downloader.StatusPending:
		extra = StatusPendingStyle.Render("Waiting...")
	case downloader.StatusCancelled:
		extra = StatusErrorStyle.Render("Cancelled")
	}

	line := fmt.Sprintf("%s %s [%s] %s • %s",
		icon, filename, progressBar, percentage, extra)

	if selected {
		return SelectedItemStyle.Render("▸ " + line)
	}
	return DownloadItemStyle.Render("  " + line)
}

func (m Model) renderHelp() string {
	keys := []struct {
		key  string
		desc string
	}{
		{"Enter", "Download"},
		{"v", "Paste Folder"},
		{"↑↓", "Navigate"},
		{"d", "Delete"},
		{"c", "Cancel"},
		{"q", "Quit"},
	}

	var parts []string
	for _, k := range keys {
		parts = append(parts, HelpKeyStyle.Render(k.key)+" "+HelpStyle.Render(k.desc))
	}

	return strings.Join(parts, " • ")
}
