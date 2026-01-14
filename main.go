package main

import (
	"fmt"
	"os"

	"godown/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Create the TUI model
	model := tui.NewModel()

	// Create the Bubble Tea program
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),       // Use alternate screen buffer
		tea.WithMouseCellMotion(), // Enable mouse support
	)

	// Run the program
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
