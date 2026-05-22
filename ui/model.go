package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"tuido/notes"
)

type AppState int

const (
	StateExplorer AppState = iota
	StateCreatingNote
	StateEditor
	StateConfirmDelete
)

var (
	borderStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("255")). // White theme
		Padding(0, 1)
		
	paneTitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("255")).
		Bold(true).
		Padding(0, 1).
		MarginBottom(1)
        
    statsTitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("255")).
		Bold(true).
		MarginBottom(1)
)

type Buffer struct {
	FilePath string
	Name     string
	TextArea textarea.Model
	Modified bool
}

type model struct {
	notesDir        string
	state           AppState
	
	// Components
	fileList        list.Model
	previewViewport viewport.Model
	nameInput       textinput.Model
	
	// Editor State
	buffers         []Buffer
	activeBuffer    int
	showExplorer    bool
	
	// Sizing
	width           int
	height          int
	listWidth       int
	previewWidth    int
	statsWidth      int
	
	// Preview Cache
	currentPreviewPath string
}

// InitialModel creates the starting state of the application
func InitialModel(notesDir string) model {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("255")).
		BorderLeftForeground(lipgloss.Color("255"))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(lipgloss.Color("241")).
		Background(lipgloss.Color("255")).
		BorderLeftForeground(lipgloss.Color("255"))

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.SetShowTitle(false) // We use our own pane title
	l.SetShowStatusBar(false)

	vp := viewport.New(0, 0)

	ti := textinput.New()
	ti.Placeholder = "Note name (e.g. Ideas.md)"
	ti.CharLimit = 100

	m := model{
		notesDir:        notesDir,
		state:           StateExplorer,
		fileList:        l,
		previewViewport: vp,
		nameInput:       ti,
		showExplorer:    true,
	}
	
	return m
}

type loadNotesMsg []list.Item
type contentRenderedMsg struct {
	content string
	path    string
}
type errMsg error
type editorFinishedMsg struct{ err error }

func loadNotesCmd(dir string) tea.Cmd {
	return func() tea.Msg {
		n, err := notes.GetNotes(dir)
		if err != nil {
			return loadNotesMsg{}
		}
		items := make([]list.Item, len(n))
		for i, note := range n {
			items[i] = note
		}
		return loadNotesMsg(items)
	}
}

func renderPreviewCmd(filePath string, width int) tea.Cmd {
	return func() tea.Msg {
		if filePath == "" {
			return contentRenderedMsg{content: "", path: ""}
		}
		content, err := os.ReadFile(filePath)
		if err != nil {
			return contentRenderedMsg{content: "Error reading file.", path: filePath}
		}

		r, _ := glamour.NewTermRenderer(
			glamour.WithAutoStyle(),
			glamour.WithWordWrap(width),
		)

		out, err := r.Render(string(content))
		if err != nil {
			return contentRenderedMsg{content: "Error rendering markdown.", path: filePath}
		}

		return contentRenderedMsg{content: out, path: filePath}
	}
}

func openExternalEditor(filePath string) tea.Cmd {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "notepad" // Fallback for Windows
	}
	
	c := exec.Command(editor, filePath)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return editorFinishedMsg{err}
	})
}

func (m *model) updateLayout() {
	if m.width == 0 {
		return
	}
	
	// Dynamic pane widths
	m.listWidth = 35
	if m.width < 100 {
		m.listWidth = m.width / 3
	}
	if m.listWidth < 25 { m.listWidth = 25 }
	
	m.statsWidth = 32
	m.previewWidth = m.width - m.listWidth - m.statsWidth
	if m.previewWidth < 20 { m.previewWidth = 20 }

	// Heights:
    // Total height = m.height
    // Menu bar (New Note) = 1 line + 1 line margin = 2 lines
    // Borders top & bottom = 2 lines
    // Pane Title + Margin = 2 lines
    // Inner height = m.height - 2 - 2 - 2 = m.height - 6
	innerH := m.height - 6
	if innerH < 5 { innerH = 5 }
	
	m.fileList.SetSize(m.listWidth-4, innerH) 
	m.previewViewport.Width = m.previewWidth - 6 // Border (2) + Padding (4)
	m.previewViewport.Height = innerH
	m.nameInput.Width = 40

	// Editor layout
	editorW := m.width
	if m.showExplorer {
		editorW = m.width - m.listWidth
		m.fileList.SetSize(m.listWidth-4, m.height-4)
	}
	
	for i := range m.buffers {
		m.buffers[i].TextArea.SetWidth(editorW - 4) 
		m.buffers[i].TextArea.SetHeight(m.height - 3) // Tab bar (1) + Help (2) = 3
	}
}

func (m *model) openBuffer(path, name string) {
	for i, b := range m.buffers {
		if b.FilePath == path {
			m.activeBuffer = i
			m.buffers[i].TextArea.Focus()
			return
		}
	}
	content, _ := os.ReadFile(path)
	ta := textarea.New()
	ta.SetValue(string(content))
	ta.CharLimit = 0
	ta.Focus()
	
	editorW := m.width
	if m.showExplorer {
		editorW = m.width - m.listWidth
	}
	ta.SetWidth(editorW - 4)
	ta.SetHeight(m.height - 3)
	
	m.buffers = append(m.buffers, Buffer{
		FilePath: path,
		Name:     name,
		TextArea: ta,
		Modified: false,
	})
	m.activeBuffer = len(m.buffers) - 1
}

func (m *model) deleteSelectedNote() tea.Cmd {
	if item, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
		_ = os.Remove(item.Path)
		
		// Remove from buffers if open
		for i, buf := range m.buffers {
			if buf.FilePath == item.Path {
				m.buffers = append(m.buffers[:i], m.buffers[i+1:]...)
				if m.activeBuffer >= len(m.buffers) {
					m.activeBuffer = len(m.buffers) - 1
				}
				if m.activeBuffer < 0 {
					m.activeBuffer = 0
				}
				break
			}
		}
		
		return loadNotesCmd(m.notesDir)
	}
	return nil
}

func (m model) Init() tea.Cmd {
	return loadNotesCmd(m.notesDir)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateLayout()
		
		if item, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
			cmds = append(cmds, renderPreviewCmd(item.Path, m.previewViewport.Width))
		}

	case loadNotesMsg:
		cmd = m.fileList.SetItems(msg)
		cmds = append(cmds, cmd)
		if len(msg) > 0 {
			if item, ok := msg[0].(notes.NoteItem); ok && m.currentPreviewPath == "" {
				m.currentPreviewPath = item.Path
				cmds = append(cmds, renderPreviewCmd(item.Path, m.previewViewport.Width))
			}
		}

	case contentRenderedMsg:
		if msg.path == m.currentPreviewPath {
			m.previewViewport.SetContent(msg.content)
			m.previewViewport.GotoTop()
		}

	case editorFinishedMsg:
		cmds = append(cmds, loadNotesCmd(m.notesDir))
		if len(m.buffers) > 0 {
			content, _ := os.ReadFile(m.buffers[m.activeBuffer].FilePath)
			m.buffers[m.activeBuffer].TextArea.SetValue(string(content))
			m.buffers[m.activeBuffer].Modified = false
		}
		if m.state == StateExplorer {
			if it, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
				cmds = append(cmds, renderPreviewCmd(it.Path, m.previewViewport.Width))
			}
		}

	case tea.MouseMsg:
		if m.state == StateEditor {
			if msg.Type == tea.MouseLeft && msg.Y == 0 {
				startX := 2
				if m.showExplorer {
					startX = m.listWidth + 2
				}
				relX := msg.X - startX
				
				styleTab := lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("255")).Bold(true)
				newNoteWidth := lipgloss.Width(styleTab.Render(" [  ] "))
				if relX >= 0 && relX < newNoteWidth {
					m.state = StateCreatingNote
					m.nameInput.SetValue("")
					m.nameInput.Focus()
					return m, nil
				}
				
				toggleBtnStr := " [ 󰍔 ] "
				if !m.showExplorer {
					toggleBtnStr = " [ 󰍕 ] "
				}
				toggleWidth := lipgloss.Width(styleTab.Render(toggleBtnStr))
				if relX >= newNoteWidth && relX < newNoteWidth+toggleWidth {
					m.showExplorer = !m.showExplorer
					m.updateLayout()
					return m, nil
				}
				
				currX := newNoteWidth + toggleWidth
				for i, buf := range m.buffers {
					indicator := ""
					if buf.Modified { indicator = " *" }
					tabText := fmt.Sprintf(" %s%s [x]", buf.Name, indicator)
					
					style := lipgloss.NewStyle().Padding(0, 1)
					if i == m.activeBuffer {
						style = style.Background(lipgloss.Color("255")).Foreground(lipgloss.Color("0")).Bold(true)
					} else {
						style = style.Foreground(lipgloss.Color("255")).Background(lipgloss.Color("238"))
					}
					tabW := lipgloss.Width(style.Render(tabText))
					
					if relX >= currX && relX < currX+tabW {
						// Check if [x] was clicked (last few characters)
						if relX >= currX+tabW-4 && relX < currX+tabW-1 {
							m.buffers = append(m.buffers[:i], m.buffers[i+1:]...)
							if m.activeBuffer >= len(m.buffers) {
								m.activeBuffer = len(m.buffers) - 1
							}
							if m.activeBuffer < 0 { m.activeBuffer = 0 }
							if len(m.buffers) > 0 {
								m.buffers[m.activeBuffer].TextArea.Focus()
							}
							return m, nil
						}
						
						m.activeBuffer = i
						m.buffers[i].TextArea.Focus()
						return m, nil
					}
					currX += tabW
				}
			}
			
			if m.showExplorer && msg.X < m.listWidth {
				// Explorer is read-only in edit mode
				return m, nil
			} else if len(m.buffers) > 0 {
				m.buffers[m.activeBuffer].TextArea, cmd = m.buffers[m.activeBuffer].TextArea.Update(msg)
				cmds = append(cmds, cmd)
			}
			
		} else if m.state == StateExplorer {
			if msg.Type == tea.MouseLeft && msg.Y == 0 {
				btnWidth := lipgloss.Width(" [  New Note (n) ] ")
				if msg.X >= 0 && msg.X < btnWidth {
					m.state = StateCreatingNote
					m.nameInput.SetValue("")
					m.nameInput.Focus()
					return m, nil
				}
				delBtnWidth := lipgloss.Width(" [ 󰆴 Delete (d) ] ")
				if msg.X >= btnWidth && msg.X < btnWidth+delBtnWidth {
					m.state = StateConfirmDelete
					return m, nil
				}
			}
			
			prev := ""
			if it, ok := m.fileList.SelectedItem().(notes.NoteItem); ok { prev = it.Path }
			
			m.fileList, cmd = m.fileList.Update(msg)
			cmds = append(cmds, cmd)
			
			if msg.Type == tea.MouseLeft {
				if msg.Y == 2 && msg.X < m.listWidth { // Click in Explorer Title area
					titleW := lipgloss.Width(paneTitleStyle.Copy().MarginBottom(0).Render(" 󰉖 Explorer "))
					xBtnW := lipgloss.Width(lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Background(lipgloss.Color("255")).Bold(true).Padding(0, 1).Render(" [x] "))
					if msg.X >= titleW && msg.X < titleW+xBtnW {
						m.state = StateConfirmDelete
						return m, nil
					}
				}

				if it, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
					if it.Path == prev && msg.Y > 2 && msg.X < m.listWidth { // Adjust for title + margin
						m.openBuffer(it.Path, it.Name)
						m.state = StateEditor
						m.updateLayout()
						return m, nil
					} else if it.Path != prev {
						m.currentPreviewPath = it.Path
						cmds = append(cmds, renderPreviewCmd(it.Path, m.previewViewport.Width))
					}
				}
				
				// Sidebar click for Delete Note
				if msg.X > m.listWidth + m.previewWidth {
					paneH := m.height - 4
					if msg.Y > paneH - 2 { // Click near bottom of sidebar
						m.state = StateConfirmDelete
						return m, nil
					}
				}
			}
			m.previewViewport, cmd = m.previewViewport.Update(msg)
			cmds = append(cmds, cmd)
		}

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.state {
		case StateConfirmDelete:
			switch msg.String() {
			case "y", "enter":
				cmds = append(cmds, m.deleteSelectedNote())
				m.state = StateExplorer
			case "n", "esc":
				m.state = StateExplorer
			}
			return m, tea.Batch(cmds...)

		case StateExplorer:
			switch msg.String() {
			case "q":
				if m.fileList.FilterState() != list.Filtering {
					return m, tea.Quit
				}
			case "n":
				if m.fileList.FilterState() != list.Filtering {
					m.state = StateCreatingNote
					m.nameInput.SetValue("")
					m.nameInput.Focus()
					return m, nil
				}
			case "d":
				if m.fileList.FilterState() != list.Filtering {
					m.state = StateConfirmDelete
					return m, nil
				}
			case "enter":
				if item, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
					m.openBuffer(item.Path, item.Name)
					m.state = StateEditor
					m.updateLayout()
					return m, nil
				}
			}
			
			prev := ""
			if it, ok := m.fileList.SelectedItem().(notes.NoteItem); ok { prev = it.Path }
			
			m.fileList, cmd = m.fileList.Update(msg)
			cmds = append(cmds, cmd)
			
			if it, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
				if prev != it.Path {
					m.currentPreviewPath = it.Path
					cmds = append(cmds, renderPreviewCmd(it.Path, m.previewViewport.Width))
				}
			}

		case StateCreatingNote:
			switch msg.String() {
			case "esc":
				m.state = StateExplorer
			case "enter":
				name := m.nameInput.Value()
				if name == "" { name = "Untitled" }
				if !strings.HasSuffix(name, ".md") { name += ".md" }
				path := filepath.Join(m.notesDir, name)
				
				if _, err := os.Stat(path); os.IsNotExist(err) {
					_ = os.WriteFile(path, []byte("# "+strings.TrimSuffix(name, ".md")+"\n"), 0644)
				}
				
				m.state = StateEditor
				cmds = append(cmds, loadNotesCmd(m.notesDir))
				m.openBuffer(path, strings.TrimSuffix(name, ".md"))
				m.updateLayout()
			default:
				m.nameInput, cmd = m.nameInput.Update(msg)
				cmds = append(cmds, cmd)
			}

		case StateEditor:
			switch msg.String() {
			case "esc":
				m.state = StateExplorer
				m.updateLayout()
				cmds = append(cmds, loadNotesCmd(m.notesDir))
				if it, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
					m.currentPreviewPath = it.Path
					cmds = append(cmds, renderPreviewCmd(it.Path, m.previewViewport.Width))
				}
			case "ctrl+n":
				m.state = StateCreatingNote
				m.nameInput.SetValue("")
				m.nameInput.Focus()
				return m, nil
			case "ctrl+b":
				m.showExplorer = !m.showExplorer
				m.updateLayout()
			case "ctrl+s":
				if len(m.buffers) > 0 {
					buf := &m.buffers[m.activeBuffer]
					_ = os.WriteFile(buf.FilePath, []byte(buf.TextArea.Value()), 0644)
					buf.Modified = false
					cmds = append(cmds, loadNotesCmd(m.notesDir))
				}
			case "ctrl+w": 
				if len(m.buffers) > 0 {
					m.buffers = append(m.buffers[:m.activeBuffer], m.buffers[m.activeBuffer+1:]...)
					if m.activeBuffer >= len(m.buffers) {
						m.activeBuffer = len(m.buffers) - 1
					}
					if m.activeBuffer < 0 {
						m.activeBuffer = 0
					}
					if len(m.buffers) > 0 {
						m.buffers[m.activeBuffer].TextArea.Focus()
					}
				}
			case "ctrl+l", "ctrl+right":
				if len(m.buffers) > 1 {
					m.activeBuffer = (m.activeBuffer + 1) % len(m.buffers)
					m.buffers[m.activeBuffer].TextArea.Focus()
				}
			case "ctrl+h", "ctrl+left":
				if len(m.buffers) > 1 {
					m.activeBuffer = (m.activeBuffer - 1 + len(m.buffers)) % len(m.buffers)
					m.buffers[m.activeBuffer].TextArea.Focus()
				}
			case "ctrl+e":
				if len(m.buffers) > 0 {
					cmds = append(cmds, openExternalEditor(m.buffers[m.activeBuffer].FilePath))
				}
			default:
				if len(m.buffers) > 0 {
					prev := m.buffers[m.activeBuffer].TextArea.Value()
					m.buffers[m.activeBuffer].TextArea, cmd = m.buffers[m.activeBuffer].TextArea.Update(msg)
					cmds = append(cmds, cmd)
					if m.buffers[m.activeBuffer].TextArea.Value() != prev {
						m.buffers[m.activeBuffer].Modified = true
					}
				}
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	if m.width == 0 {
		return "Initializing..."
	}

	switch m.state {
	case StateConfirmDelete:
		name := ""
		if item, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
			name = item.Name
		}
		overlay := borderStyle.Copy().
			BorderForeground(lipgloss.Color("196")). // Red for danger
			Padding(2, 4).
			Render(
				lipgloss.JoinVertical(lipgloss.Center,
					statsTitleStyle.Render(" Delete Note?"),
					"",
					lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Render(fmt.Sprintf("Are you sure you want to delete '%s'?", name)),
					"",
					lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("(y: Delete, n: Cancel)"),
				),
			)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, overlay)

	case StateCreatingNote:
		overlay := borderStyle.Copy().
			Padding(2, 4).
			Render(
				lipgloss.JoinVertical(lipgloss.Center,
					statsTitleStyle.Render(" Create New Note"),
					"",
					m.nameInput.View(),
					"",
					lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("(Enter to create, Esc to cancel)"),
				),
			)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, overlay)

	case StateExplorer:
		// Menu Bar
		menuBar := lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().
				Padding(0, 1).
				MarginBottom(1).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("255")).
				Bold(true).
				Render(" [  New Note (n) ] "),
			lipgloss.NewStyle().
				Padding(0, 1).
				MarginBottom(1).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("196")). // Red background for delete
				Bold(true).
				Render(" [ 󰆴 Delete (d) ] "),
		)

		paneH := m.height - 4
		if paneH < 10 { paneH = 10 }

		// Left: List
		lStyle := borderStyle.Copy().Width(m.listWidth).Height(paneH)
		explorerTitle := lipgloss.JoinHorizontal(lipgloss.Center,
			paneTitleStyle.Copy().MarginBottom(0).Render(" 󰉖 Explorer "),
			lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Background(lipgloss.Color("255")).Bold(true).Padding(0, 1).Render(" [x] "),
		)
		listContent := lipgloss.JoinVertical(lipgloss.Left,
			explorerTitle,
			"", // Margin
			m.fileList.View(),
		)
		listView := lStyle.Render(listContent)

		// Middle: Preview
		pvStyle := borderStyle.Copy().Width(m.previewWidth).Height(paneH).Padding(0, 2)
		previewContent := lipgloss.JoinVertical(lipgloss.Left,
			paneTitleStyle.Render(" 󰈈 Preview "),
			m.previewViewport.View(),
		)
		previewView := pvStyle.Render(previewContent)

		// Right: Stats (Truncate strings to fit in width)
		stStyle := borderStyle.Copy().Width(m.statsWidth).Height(paneH)
		
		sidebarText := "No note selected."
		if item, ok := m.fileList.SelectedItem().(notes.NoteItem); ok {
			stats, err := notes.ParseNoteStats(item.Path)
			if err == nil {
				// Use exact padding to prevent wrapping
				sidebarText = fmt.Sprintf(
					"%s\n\n%s: %d\n\nTasks:\n- Total: %d\n- Done: %d\n- Pend: %d\n\n\n[ Double-click note ]\n[ or press Enter ]\n[ to edit ]\n\n\n[ Delete Note (d) ]",
					statsTitleStyle.Render(item.Name),
					"Words", stats.WordCount,
					stats.TotalTasks,
					stats.CompletedTasks,
					stats.PendingTasks,
				)
			}
		}
		
		// Force wrap or cut sidebar text to fit exactly
		truncSidebar := lipgloss.NewStyle().MaxWidth(m.statsWidth - 2).Render(sidebarText)
		
		sidebarContent := lipgloss.JoinVertical(lipgloss.Left,
			paneTitleStyle.Render(" 󰋚 Details "),
			truncSidebar,
		)
		sidebarView := stStyle.Render(sidebarContent)

		panes := lipgloss.JoinHorizontal(lipgloss.Top, listView, previewView, sidebarView)
		return lipgloss.JoinVertical(lipgloss.Left, menuBar, panes)

	case StateEditor:
		var views []string
		
		if m.showExplorer {
			lStyle := borderStyle.Copy().Width(m.listWidth).Height(m.height - 2)
			listContent := lipgloss.JoinVertical(lipgloss.Left,
				paneTitleStyle.Render(" 󰉖 Explorer "),
				m.fileList.View(),
			)
			views = append(views, lStyle.Render(listContent))
		}
		
		if len(m.buffers) == 0 {
			emptyMsg := lipgloss.Place(
				m.width - m.listWidth, 
				m.height, 
				lipgloss.Center, lipgloss.Center, 
				"No open buffers.\nSelect a file or press Esc to return.",
			)
			views = append(views, emptyMsg)
			return lipgloss.JoinHorizontal(lipgloss.Top, views...)
		}
		
		var tabs []string
		tabs = append(tabs, lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("255")).Bold(true).Render(" [  ] "))
		toggleBtn := " [ 󰍔 ] "
		if !m.showExplorer {
			toggleBtn = " [ 󰍕 ] "
		}
		tabs = append(tabs, lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("255")).Bold(true).Render(toggleBtn))
		
		for i, buf := range m.buffers {
			style := lipgloss.NewStyle().Padding(0, 1)
			if i == m.activeBuffer {
				style = style.Background(lipgloss.Color("255")).Foreground(lipgloss.Color("0")).Bold(true)
			} else {
				style = style.Foreground(lipgloss.Color("255")).Background(lipgloss.Color("238"))
			}
			indicator := ""
			if buf.Modified { indicator = " *" }
			tabText := fmt.Sprintf(" %s%s [x]", buf.Name, indicator)
			tabs = append(tabs, style.Render(tabText))
		}
		
		tabBar := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
		helpText := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).MarginTop(1).Render("Ctrl+S: Save | Ctrl+W: Close | Ctrl+H/L: Cycle | Esc: Menu | Ctrl+E: Ext Editor")
		
		activeTA := m.buffers[m.activeBuffer].TextArea.View()
		
		editorArea := lipgloss.JoinVertical(lipgloss.Left, tabBar, activeTA, helpText)
		editorView := lipgloss.NewStyle().Padding(0, 2).Render(editorArea) 
		
		views = append(views, editorView)
		return lipgloss.JoinHorizontal(lipgloss.Top, views...)
		
	default:
		return "Unknown State"
	}
}