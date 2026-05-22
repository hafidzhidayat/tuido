package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"tuido/config"
	"tuido/ui"
)

func main() {
	notesDir, err := config.GetNotesDir()
	if err != nil {
		fmt.Printf("Error initializing config: %v\n", err)
		os.Exit(1)
	}

	// Initialize the Bubble Tea program with AltScreen (fullscreen) and Mouse support
	p := tea.NewProgram(
		ui.InitialModel(notesDir),
		tea.WithAltScreen(),
		tea.WithMouseAllMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error starting TUI-DO: %v\n", err)
		os.Exit(1)
	}
}
