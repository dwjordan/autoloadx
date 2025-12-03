package composer

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fsnotify/fsnotify"
)

// watchAutoloadFiles watches the vendor/composer directory for changes.
func watchAutoloadFiles(projectRoot string) tea.Cmd {
	return func() tea.Msg {
		go func() {
			watcher, err := fsnotify.NewWatcher()
			if err != nil {
				return
			}
			defer watcher.Close()

			composerDir := filepath.Join(projectRoot, "vendor", "composer")
			if err := watcher.Add(composerDir); err != nil {
				return
			}

			autoloadFiles := map[string]bool{
				"autoload_psr4.php":       true,
				"autoload_files.php":      true,
				"autoload_namespaces.php": true,
			}

			for {
				select {
				case event, ok := <-watcher.Events:
					if !ok {
						return
					}
					fileName := filepath.Base(event.Name)
					if autoloadFiles[fileName] && (event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create) {
						_ = event
					}
				case err, ok := <-watcher.Errors:
					if !ok {
						return
					}
					_ = err
				}
			}
		}()
		return nil
	}
}

// refreshData re-parses all autoload files and updates the model while preserving selection and filter state.
func (m Model) refreshData() (Model, tea.Cmd) {
	currentMode := m.Mode
	currentSelectedLeft := m.SelectedLeft
	currentFilterText := m.FilterText
	currentIsFiltering := m.IsFiltering

	psr4Map, namespaces, err := ParseAutoloadPSR4(m.ProjectRoot)
	if err != nil {
		return m, func() tea.Msg {
			return ErrorMsg{Err: fmt.Errorf("failed to parse autoload_psr4.php: %w", err)}
		}
	}

	autoloadFiles, err := ParseAutoloadFiles(m.ProjectRoot)
	if err != nil {
		return m, func() tea.Msg {
			return ErrorMsg{Err: fmt.Errorf("failed to parse autoload_files.php: %w", err)}
		}
	}

	namespacesMap, namespacesKeys, err := ParseAutoloadNamespaces(m.ProjectRoot)
	if err != nil {
		return m, func() tea.Msg {
			return ErrorMsg{Err: fmt.Errorf("failed to parse autoload_namespaces.php: %w", err)}
		}
	}

	m.PSR4State.Namespaces = namespaces
	m.PSR4State.PSR4Map = psr4Map
	m.FilesState.AutoloadFiles = autoloadFiles
	m.NamespacesState.NamespacesMap = namespacesMap
	m.NamespacesState.NamespacesKeys = namespacesKeys

	m.FilterText = currentFilterText
	m.IsFiltering = currentIsFiltering

	if m.IsFiltering && m.FilterText != "" {
		(&m).applyFilter()
	} else {
		m.PSR4State.FilteredNamespaces = m.PSR4State.Namespaces
		m.FilesState.FilteredFiles = m.FilesState.AutoloadFiles
		m.NamespacesState.FilteredNamespacesPSR0 = m.NamespacesState.NamespacesKeys
	}

	if currentSelectedLeft >= len(m.getCurrentFilteredItems()) {
		currentSelectedLeft = max(0, len(m.getCurrentFilteredItems())-1)
	}
	m.SelectedLeft = currentSelectedLeft
	m.LeftOffset = 0

	switch currentMode {
	case ModePSR4:
		if len(m.PSR4State.FilteredNamespaces) > 0 && m.SelectedLeft < len(m.PSR4State.FilteredNamespaces) {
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
		}
	case ModeFiles:
		if len(m.FilesState.FilteredFiles) > 0 && m.SelectedLeft < len(m.FilesState.FilteredFiles) {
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
			}
			m.FilesState.Viewport.SetContent(padContentRight(strings.Join(m.FilesState.FormattedContent, "\n")))
		}
	case ModeNamespaces:
		if len(m.NamespacesState.FilteredNamespacesPSR0) > 0 && m.SelectedLeft < len(m.NamespacesState.FilteredNamespacesPSR0) {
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

	return m, nil
}
