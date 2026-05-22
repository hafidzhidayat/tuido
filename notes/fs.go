package notes

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

type NoteItem struct {
	Name      string
	Path      string
	UpdatedAt time.Time
}

// Implement list.Item interface
func (n NoteItem) Title() string       { return " " + n.Name }
func (n NoteItem) Description() string { return "Last modified: " + n.UpdatedAt.Format("Jan 02, 2006 15:04") }
func (n NoteItem) FilterValue() string { return n.Name }

func GetNotes(dir string) ([]NoteItem, error) {
	var notes []NoteItem
	
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			notes = append(notes, NoteItem{
				Name:      strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())),
				Path:      filepath.Join(dir, entry.Name()),
				UpdatedAt: info.ModTime(),
			})
		}
	}
	return notes, nil
}
