package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	primaryColor = lipgloss.Color("#00D9FF") // Cyan
	successColor = lipgloss.Color("#00FF88") // Green
	warningColor = lipgloss.Color("#FFD700") // Yellow
	errorColor   = lipgloss.Color("#FF5555") // Red
	mutedColor   = lipgloss.Color("#6B7280") // Gray
	bgColor      = lipgloss.Color("#1a1b26") // Dark background

	// Title style
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			MarginBottom(1)

	// Folder path style
	FolderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A78BFA")).
			Italic(true)

	// Input box style
	InputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(0, 1).
			MarginTop(1).
			MarginBottom(1)

	// Input prompt style
	InputPromptStyle = lipgloss.NewStyle().
				Foreground(primaryColor).
				Bold(true)

	// Download item styles
	DownloadItemStyle = lipgloss.NewStyle().
				Padding(0, 1)

	SelectedItemStyle = lipgloss.NewStyle().
				Padding(0, 1).
				Background(lipgloss.Color("#2d2d3d"))

	// Status styles
	StatusDownloadingStyle = lipgloss.NewStyle().
				Foreground(primaryColor)

	StatusCompletedStyle = lipgloss.NewStyle().
				Foreground(successColor)

	StatusErrorStyle = lipgloss.NewStyle().
				Foreground(errorColor)

	StatusPendingStyle = lipgloss.NewStyle().
				Foreground(warningColor)

	// Progress bar styles
	ProgressBarFilled = lipgloss.NewStyle().
				Foreground(successColor)

	ProgressBarEmpty = lipgloss.NewStyle().
				Foreground(mutedColor)

	// Speed and size style
	SpeedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#818CF8")).
			Italic(true)

	// Help style
	HelpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			MarginTop(1)

	HelpKeyStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true)

	// Section header
	SectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#F472B6")).
			MarginTop(1)

	// Message styles
	SuccessMessageStyle = lipgloss.NewStyle().
				Foreground(successColor)

	ErrorMessageStyle = lipgloss.NewStyle().
				Foreground(errorColor)

	// Box style for download list
	ListBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(mutedColor).
			Padding(0, 1).
			MarginTop(1)
)

// StatusIcon returns an icon for the download status
func StatusIcon(downloading, completed, hasError bool) string {
	switch {
	case hasError:
		return ErrorMessageStyle.Render("✗")
	case completed:
		return SuccessMessageStyle.Render("✓")
	case downloading:
		return StatusDownloadingStyle.Render("▶")
	default:
		return StatusPendingStyle.Render("○")
	}
}

// RenderProgressBar creates a progress bar string
func RenderProgressBar(progress float64, width int) string {
	filled := int(progress * float64(width))
	empty := width - filled

	bar := ""
	for i := 0; i < filled; i++ {
		bar += ProgressBarFilled.Render("█")
	}
	for i := 0; i < empty; i++ {
		bar += ProgressBarEmpty.Render("░")
	}

	return bar
}
