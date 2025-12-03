package composer

import (
	"fmt"
	"strings"
)

// padContentRight adds a trailing space to each line to allow scrolling to see the last character.
func padContentRight(content string) string {
	if content == "" {
		return ""
	}
	lines := strings.Split(content, "\n")
	padded := make([]string, len(lines))
	for i, line := range lines {
		padded[i] = line + " "
	}
	return strings.Join(padded, "\n")
}

// updateViewportSizes calculates and updates all viewport dimensions.
func (m *Model) updateViewportSizes() {
	availableForPaneContent := m.Height - bottomBarHeight - (borderWidth * 2)
	if availableForPaneContent < 1 {
		availableForPaneContent = 1
	}
	availableForContent := m.Width - (borderWidth*2 + spacingWidth)
	rightContentWidth := availableForContent - ((availableForContent * leftPaneRatio) / (leftPaneRatio + rightPaneRatio))
	if rightContentWidth < minPaneWidth {
		rightContentWidth = minPaneWidth
	}
	viewportWidth := rightContentWidth - 2
	if viewportWidth < 1 {
		viewportWidth = 1
	}

	m.PSR4State.Viewport.Width = viewportWidth
	m.PSR4State.Viewport.Height = availableForPaneContent
	m.FilesState.Viewport.Width = viewportWidth
	m.FilesState.Viewport.Height = availableForPaneContent
	m.NamespacesState.Viewport.Width = viewportWidth
	m.NamespacesState.Viewport.Height = availableForPaneContent
}

// loadPSR4Files loads PSR4 files for the selected namespace.
func (m *Model) loadPSR4Files() {
	items := m.PSR4State.FilteredNamespaces
	if len(items) == 0 || m.SelectedLeft >= len(items) {
		return
	}
	ns := items[m.SelectedLeft]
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

// loadFileContent loads file content for the selected file.
func (m *Model) loadFileContent() {
	items := m.FilesState.FilteredFiles
	if len(items) == 0 || m.SelectedLeft >= len(items) {
		return
	}
	filePath := items[m.SelectedLeft]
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

// loadNamespacesFiles loads namespace files for the selected namespace.
func (m *Model) loadNamespacesFiles() {
	items := m.NamespacesState.FilteredNamespacesPSR0
	if len(items) == 0 || m.SelectedLeft >= len(items) {
		return
	}
	ns := items[m.SelectedLeft]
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

// loadContentForSelection loads content based on current mode and selection.
func (m *Model) loadContentForSelection() {
	switch m.Mode {
	case ModePSR4:
		m.loadPSR4Files()
	case ModeFiles:
		m.loadFileContent()
	case ModeNamespaces:
		m.loadNamespacesFiles()
	}
}

// calculateMaxLines calculates the maximum number of visible lines.
func (m *Model) calculateMaxLines() int {
	maxLines := m.Height - bottomBarHeight - (borderWidth * 2)
	if maxLines < 1 {
		maxLines = 1
	}
	return maxLines
}

// navigateUp handles up/w key navigation for all modes.
func (m *Model) navigateUp() {
	if m.SelectedLeft > 0 {
		m.SelectedLeft--
		if m.SelectedLeft < m.LeftOffset {
			m.LeftOffset--
		}
		m.loadContentForSelection()
	}
}

// navigateDown handles down/s/j key navigation for all modes.
func (m *Model) navigateDown() {
	maxLines := m.calculateMaxLines()
	items := m.getCurrentFilteredItems()
	if m.SelectedLeft < len(items)-1 {
		m.SelectedLeft++
		if m.SelectedLeft >= m.LeftOffset+maxLines {
			m.LeftOffset++
		}
		m.loadContentForSelection()
	}
}
