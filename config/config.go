package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// GetNotesDir returns the path to the notes directory, creating it if necessary.
func GetNotesDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	
	// Default to ~/tuido-notes
	dir := filepath.Join(home, "tuido-notes")
	
	// Ensure the directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("could not create notes directory: %w", err)
	}

	// Check if the directory is empty and create a welcome note if it is
	entries, err := os.ReadDir(dir)
	if err == nil && len(entries) == 0 {
		welcomePath := filepath.Join(dir, "Welcome.md")
		welcomeContent := `# Welcome to TUI-DO! 🎉

This is your new beautiful terminal-based note-taking app.

## Features
- **File Explorer**: Browse your notes with mouse or keyboard.
- **Markdown Rendering**: Beautiful rendering with Glamour.
- **Hybrid Editor**: Quick edits right here, or press 'Shift+E' to use your favorite external editor.

## Tasks Demo
Try checking these off:
- [x] Install TUI-DO
- [ ] Write your first note
- [ ] Master the keyboard shortcuts

Press 'e' now to quick-edit this file, and 'Esc' when done!
`
		_ = os.WriteFile(welcomePath, []byte(welcomeContent), 0644)
	}
	
	return dir, nil
}
