package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("201")).Bold(true)
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	dirStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("33"))
	fileStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
	headerStyle = lipgloss.NewStyle().Background(lipgloss.Color("235")).Foreground(lipgloss.Color("250")).Padding(0, 1)
)

var audioExtensions = map[string]bool{
	".mp3": true, ".flac": true, ".wav": true, ".ogg": true, ".m4a": true,
}

type model struct {
	path        string
	entries     []os.DirEntry
	cursor      int
	startIndex  int
	maxVisible  int
	errMsg      string
	playing     string
	playerCmd   *exec.Cmd
}

func (m *model) readDir() {
	allEntries, err := os.ReadDir(m.path)
	if err != nil {
		if os.IsPermission(err) {
			m.errMsg = "Error: No permissions to read files"
		} else {
			m.errMsg = "Error: " + err.Error()
		}
		m.entries = nil
		return
	}

	var filtered []os.DirEntry
	for _, e := range allEntries {
		if e.IsDir() {
			filtered = append(filtered, e)
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if audioExtensions[ext] {
			filtered = append(filtered, e)
		}
	}

	m.errMsg = ""
	m.entries = filtered
	m.cursor = 0
	m.startIndex = 0
}

func initialModel() model {
	cwd, _ := os.Getwd()
	m := model{path: cwd, maxVisible: 15}
	m.readDir()
	return m
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.maxVisible = msg.Height - 8
		if m.maxVisible < 1 { m.maxVisible = 1 }

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.playerCmd != nil && m.playerCmd.Process != nil {
				m.playerCmd.Process.Kill()
			}
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.startIndex {
					m.startIndex = m.cursor
				}
			}

		case "down", "j":
			if m.cursor < len(m.entries)-1 {
				m.cursor++
				if m.cursor >= m.startIndex+m.maxVisible {
					m.startIndex = m.cursor - m.maxVisible + 1
				}
			}

		case "enter":
			if len(m.entries) == 0 { return m, nil }
			selected := m.entries[m.cursor]
			newPath := filepath.Join(m.path, selected.Name())

			if selected.IsDir() {
				m.path = newPath
				m.readDir()
			} else {
				m.playing = selected.Name()
				if m.playerCmd != nil && m.playerCmd.Process != nil {
					m.playerCmd.Process.Kill()
				}
				m.playerCmd = exec.Command("ffplay", "-nodisp", "-autoexit", newPath)
				_ = m.playerCmd.Start()
			}

		case "backspace", "h":
			m.path = filepath.Dir(m.path)
			m.readDir()
		}
	}
	return m, nil
}

func (m model) View() string {
	header := headerStyle.Render(fmt.Sprintf(" Path: %s ", m.path))
	s := header + "\n\n"

	if m.errMsg != "" {
		s += errorStyle.Render(m.errMsg) + "\n\n"
	} else if len(m.entries) == 0 {
		s += "  (No audio files here)\n"
	} else {
		endIndex := m.startIndex + m.maxVisible
		if endIndex > len(m.entries) {
			endIndex = len(m.entries)
		}

		for i := m.startIndex; i < endIndex; i++ {
			entry := m.entries[i]
			cursor := " "
			if m.cursor == i {
				cursor = cursorStyle.Render(">")
			}

			name := entry.Name()
			if entry.IsDir() {
				s += fmt.Sprintf("%s %s/\n", cursor, dirStyle.Render(name))
			} else {
				s += fmt.Sprintf("%s %s\n", cursor, fileStyle.Render(name))
			}
		}

		if len(m.entries) > m.maxVisible {
			s += fmt.Sprintf("\n  -- %d/%d --\n", m.cursor+1, len(m.entries))
		}
	}

	footer := "\n q: quit | enter: play/open | h: back"
	if m.playing != "" {
		footer += "\n\n " + lipgloss.NewStyle().Foreground(lipgloss.Color("82")).Render("󰎈 Playing: " + m.playing)
	}
	return s + footer
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v", err)
		os.Exit(1)
	}
}
