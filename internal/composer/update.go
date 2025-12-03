package composer

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	// Handle viewport messages based on mode
	switch m.Mode {
	case ModePSR4:
		m.PSR4State.Viewport, cmd = m.PSR4State.Viewport.Update(msg)
		cmds = append(cmds, cmd)
	case ModeFiles:
		m.FilesState.Viewport, cmd = m.FilesState.Viewport.Update(msg)
		cmds = append(cmds, cmd)
	case ModeNamespaces:
		m.NamespacesState.Viewport, cmd = m.NamespacesState.Viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	switch msg := msg.(type) {
	case FileChangeMsg:
		cmds = append(cmds, watchAutoloadFiles(m.ProjectRoot))
		refreshedModel, refreshCmd := m.refreshData()
		if refreshCmd != nil {
			cmds = append(cmds, refreshCmd)
		}
		return refreshedModel, tea.Batch(cmds...)
	case ErrorMsg:
		return m, tea.Batch(cmds...)
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.updateViewportSizes()
		return m, tea.Batch(cmds...)
	case tea.KeyMsg:
		if m.ShowHelp {
			keyStr := msg.String()
			if keyStr == "esc" || keyStr == "q" {
				m.ShowHelp = false
				return m, tea.Batch(cmds...)
			}
			return m, tea.Batch(cmds...)
		}

		if m.IsFiltering {
			keyStr := msg.String()
			if keyStr == "1" || keyStr == "f1" || keyStr == "2" || keyStr == "f2" ||
				keyStr == "3" || keyStr == "f3" {
				m.IsFiltering = false
				m.FilterText = ""
			} else {
				switch keyStr {
				case "esc":
					m.IsFiltering = false
					m.FilterText = ""
					m.PSR4State.FilteredNamespaces = m.PSR4State.Namespaces
					m.FilesState.FilteredFiles = m.FilesState.AutoloadFiles
					m.NamespacesState.FilteredNamespacesPSR0 = m.NamespacesState.NamespacesKeys
					m.SelectedLeft = 0
					m.LeftOffset = 0
					return m, tea.Batch(cmds...)
				case "backspace":
					if len(m.FilterText) > 0 {
						m.FilterText = m.FilterText[:len(m.FilterText)-1]
						m.applyFilter()
					}
					return m, tea.Batch(cmds...)
				case "enter":
					m.IsFiltering = false
					return m, tea.Batch(cmds...)
				default:
					if len(msg.Runes) > 0 && msg.Runes[0] >= 32 && msg.Runes[0] != 127 {
						m.FilterText += string(msg.Runes)
						m.applyFilter()
					}
					return m, tea.Batch(cmds...)
				}
			}
		}

		switch {
		case key.Matches(msg, keys.Quit):
			if m.IsFiltering {
				m.IsFiltering = false
				m.FilterText = ""
				m.PSR4State.FilteredNamespaces = m.PSR4State.Namespaces
				m.FilesState.FilteredFiles = m.FilesState.AutoloadFiles
				return m, tea.Batch(cmds...)
			}
			return m, tea.Quit
		case key.Matches(msg, keys.Help):
			m.ShowHelp = true
			return m, tea.Batch(cmds...)
		case key.Matches(msg, keys.Filter):
			m.IsFiltering = true
			m.FilterText = ""
			return m, tea.Batch(cmds...)
		case key.Matches(msg, keys.ModePSR4):
			m.Mode = ModePSR4
			m.SelectedLeft = 0
			m.LeftOffset = 0
			m.SelectedRight = 0
			m.RightOffset = 0
			m.updateViewportSizes()
			m.FilterText = ""
			m.IsFiltering = false
			m.PSR4State.FilteredNamespaces = m.PSR4State.Namespaces
			if len(m.PSR4State.FilteredNamespaces) > 0 {
				ns := m.PSR4State.FilteredNamespaces[0]
				dirs, ok := m.PSR4State.PSR4Map[ns]
				if ok {
					m.PSR4State.PSR4Files = listPHPFiles(dirs, m.ProjectRoot)
					if len(m.PSR4State.PSR4Files) == 0 {
						m.PSR4State.PSR4Files = []string{"(no PHP files found)"}
					}
				} else {
					m.PSR4State.PSR4Files = []string{"(namespace not found)"}
				}
				m.PSR4State.Viewport.SetContent(padContentRight(strings.Join(m.PSR4State.PSR4Files, "\n")))
			} else {
				m.PSR4State.PSR4Files = []string{"(no namespaces)"}
				m.PSR4State.Viewport.SetContent(padContentRight("(no namespaces)"))
			}
			return m, tea.Batch(cmds...)
		case key.Matches(msg, keys.ModeFiles):
			m.Mode = ModeFiles
			m.SelectedLeft = 0
			m.LeftOffset = 0
			m.SelectedRight = 0
			m.RightOffset = 0
			m.updateViewportSizes()
			m.FilterText = ""
			m.IsFiltering = false
			m.FilesState.FilteredFiles = m.FilesState.AutoloadFiles
			if len(m.FilesState.FilteredFiles) > 0 {
				filePath := m.FilesState.FilteredFiles[0]
				content, err := ReadFileContent(filePath)
				if err != nil {
					m.FilesState.FileContent = []string{fmt.Sprintf("Error reading file: %v", err)}
					m.FilesState.FormattedContent = m.FilesState.FileContent
					m.FilesState.CurrentFilePath = ""
					m.FilesState.Viewport.SetContent(padContentRight(strings.Join(m.FilesState.FormattedContent, "\n")))
				} else {
					m.FilesState.FileContent = content
					m.FilesState.FormattedContent = FormatFileContentWithLineNumbers(content, filePath)
					m.FilesState.CurrentFilePath = filePath
					// Update viewport content
					m.FilesState.Viewport.SetContent(padContentRight(strings.Join(m.FilesState.FormattedContent, "\n")))
				}
			} else {
				m.FilesState.FileContent = nil
				m.FilesState.FormattedContent = nil
				m.FilesState.CurrentFilePath = ""
				m.FilesState.Viewport.SetContent(padContentRight(""))
			}
			return m, tea.Batch(cmds...)
		case key.Matches(msg, keys.ModeNamespaces):
			m.Mode = ModeNamespaces
			m.SelectedLeft = 0
			m.LeftOffset = 0
			m.updateViewportSizes()
			m.FilterText = ""
			m.IsFiltering = false
			m.NamespacesState.FilteredNamespacesPSR0 = m.NamespacesState.NamespacesKeys
			if len(m.NamespacesState.FilteredNamespacesPSR0) > 0 {
				ns := m.NamespacesState.FilteredNamespacesPSR0[0]
				dirs, ok := m.NamespacesState.NamespacesMap[ns]
				if ok {
					files := listPHPFiles(dirs, m.ProjectRoot)
					if len(files) == 0 {
						files = []string{"(no PHP files found)"}
					}
					m.NamespacesState.Viewport.SetContent(padContentRight(strings.Join(files, "\n")))
				} else {
					m.NamespacesState.Viewport.SetContent(padContentRight("(namespace not found)"))
				}
			}
			return m, tea.Batch(cmds...)
		case key.Matches(msg, keys.Up):
			m.navigateUp()
		case key.Matches(msg, keys.Down):
			m.navigateDown()
		case key.Matches(msg, keys.Enter):
			m.loadContentForSelection()
		default:
			keyStr := msg.String()
			if keyStr == "h" || keyStr == "a" || keyStr == "l" || keyStr == "d" {
				return m, tea.Batch(cmds...)
			}
		}
	}

	return m, tea.Batch(cmds...)
}

// applyFilter filters the left pane items based on FilterText.
func (m *Model) applyFilter() {
	filterLower := strings.ToLower(m.FilterText)
	if filterLower == "" {
		m.PSR4State.FilteredNamespaces = m.PSR4State.Namespaces
		m.FilesState.FilteredFiles = m.FilesState.AutoloadFiles
		m.NamespacesState.FilteredNamespacesPSR0 = m.NamespacesState.NamespacesKeys
	} else {
		m.PSR4State.FilteredNamespaces = []string{}
		for _, ns := range m.PSR4State.Namespaces {
			if strings.Contains(strings.ToLower(ns), filterLower) {
				m.PSR4State.FilteredNamespaces = append(m.PSR4State.FilteredNamespaces, ns)
			}
		}
		m.FilesState.FilteredFiles = []string{}
		for _, file := range m.FilesState.AutoloadFiles {
			displayItem := file
			if rel, err := filepath.Rel(m.ProjectRoot, file); err == nil {
				displayItem = rel
			}
			displayItem = strings.TrimPrefix(displayItem, "vendor/")
			if strings.Contains(strings.ToLower(displayItem), filterLower) {
				m.FilesState.FilteredFiles = append(m.FilesState.FilteredFiles, file)
			}
		}
		m.NamespacesState.FilteredNamespacesPSR0 = []string{}
		for _, ns := range m.NamespacesState.NamespacesKeys {
			if strings.Contains(strings.ToLower(ns), filterLower) {
				m.NamespacesState.FilteredNamespacesPSR0 = append(m.NamespacesState.FilteredNamespacesPSR0, ns)
			}
		}
	}
	if m.Mode == ModePSR4 && m.SelectedLeft >= len(m.PSR4State.FilteredNamespaces) {
		m.SelectedLeft = 0
		m.LeftOffset = 0
	}
	if m.Mode == ModeFiles && m.SelectedLeft >= len(m.FilesState.FilteredFiles) {
		m.SelectedLeft = 0
		m.LeftOffset = 0
	}
	if m.Mode == ModeNamespaces && m.SelectedLeft >= len(m.NamespacesState.FilteredNamespacesPSR0) {
		m.SelectedLeft = 0
		m.LeftOffset = 0
	}

	if m.Mode == ModePSR4 && len(m.PSR4State.FilteredNamespaces) > 0 {
		ns := m.PSR4State.FilteredNamespaces[m.SelectedLeft]
		dirs, ok := m.PSR4State.PSR4Map[ns]
		if ok {
			m.PSR4State.PSR4Files = listPHPFiles(dirs, m.ProjectRoot)
			if len(m.PSR4State.PSR4Files) == 0 {
				m.PSR4State.PSR4Files = []string{"(no PHP files found)"}
			}
		} else {
			m.PSR4State.PSR4Files = []string{"(namespace not found)"}
		}
		m.PSR4State.Viewport.SetContent(padContentRight(strings.Join(m.PSR4State.PSR4Files, "\n")))
	} else if m.Mode == ModeFiles && len(m.FilesState.FilteredFiles) > 0 {
		filePath := m.FilesState.FilteredFiles[m.SelectedLeft]
		content, err := ReadFileContent(filePath)
		if err != nil {
			m.FilesState.FileContent = []string{fmt.Sprintf("Error reading file: %v", err)}
			m.FilesState.FormattedContent = m.FilesState.FileContent
			m.FilesState.CurrentFilePath = ""
		} else {
			m.FilesState.FileContent = content
			m.FilesState.FormattedContent = FormatFileContentWithLineNumbers(content, filePath)
			m.FilesState.CurrentFilePath = filePath
			m.FilesState.Viewport.SetContent(padContentRight(strings.Join(m.FilesState.FormattedContent, "\n")))
		}
	} else if m.Mode == ModeNamespaces && len(m.NamespacesState.FilteredNamespacesPSR0) > 0 {
		ns := m.NamespacesState.FilteredNamespacesPSR0[m.SelectedLeft]
		dirs, ok := m.NamespacesState.NamespacesMap[ns]
		if ok {
			files := listPHPFiles(dirs, m.ProjectRoot)
			if len(files) == 0 {
				files = []string{"(no PHP files found)"}
			}
			m.NamespacesState.Viewport.SetContent(padContentRight(strings.Join(files, "\n")))
		} else {
			m.NamespacesState.Viewport.SetContent(padContentRight("(namespace not found)"))
		}
	}
}
