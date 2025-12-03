package composer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.Width == 0 {
		m.Width = 80
	}
	if m.Height == 0 {
		m.Height = 24
	}

	availableForContent := m.Width - totalSpacing
	leftContentWidth := (availableForContent * leftPaneRatio) / (leftPaneRatio + rightPaneRatio)
	rightContentWidth := availableForContent - leftContentWidth

	if leftContentWidth < minPaneWidth {
		leftContentWidth = minPaneWidth
	}
	if rightContentWidth < minPaneWidth {
		rightContentWidth = minPaneWidth
	}

	availableForPaneContent := m.Height - bottomBarHeight - (borderWidth * 2)
	if availableForPaneContent < 1 {
		availableForPaneContent = 1
	}

	leftStyle := baseLeftStyle.Width(leftContentWidth).Height(availableForPaneContent)
	rightStyle := baseRightStyle.Width(rightContentWidth).Height(availableForPaneContent)
	maxLines := availableForPaneContent
	if maxLines < 1 {
		maxLines = 1
	}

	// Render left pane
	var items []string
	switch m.Mode {
	case ModePSR4:
		items = m.PSR4State.FilteredNamespaces
	case ModeFiles:
		items = m.FilesState.FilteredFiles
	case ModeNamespaces:
		items = m.NamespacesState.FilteredNamespacesPSR0
	}
	itemCount := len(items)
	maxItemWidth := leftContentWidth - borderWidth*2 - 2
	left := renderLeftPaneItems(items, m.LeftOffset, maxLines, maxItemWidth, m.SelectedLeft, leftContentWidth, m.ProjectRoot, m.Mode == ModeFiles)
	leftRendered := leftStyle.Render(left)

	// Overlay item count on bottom border
	countText := fmt.Sprintf("[%d]", itemCount)
	countStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	countDisplay := countStyle.Render(countText)
	leftLines := strings.Split(leftRendered, "\n")
	if len(leftLines) > 0 {
		lastLine := leftLines[len(leftLines)-1]
		visualWidth := visualLength(lastLine)
		countStartPos := visualWidth - 1 - len(countText)
		if countStartPos >= 0 {
			stringStartPos, stringEndPos := findSafeReplacementRange(lastLine, countStartPos, len(countText))
			leftLines[len(leftLines)-1] = lastLine[:stringStartPos] + countDisplay + lastLine[stringEndPos:]
		}
		left = strings.Join(leftLines, "\n")
	} else {
		left = leftRendered
	}

	// Render right pane
	var right string
	viewportWidth := rightContentWidth - 2
	switch m.Mode {
	case ModePSR4:
		if len(m.PSR4State.PSR4Files) == 0 {
			right = "(select a namespace)"
		} else {
			m.PSR4State.Viewport.Width = viewportWidth
			m.PSR4State.Viewport.Height = maxLines
			right = m.PSR4State.Viewport.View()
		}
	case ModeFiles:
		if len(m.FilesState.FormattedContent) == 0 {
			right = "(select a file)"
		} else {
			m.FilesState.Viewport.Width = viewportWidth
			m.FilesState.Viewport.Height = maxLines
			right = m.FilesState.Viewport.View()
		}
	case ModeNamespaces:
		m.NamespacesState.Viewport.Width = viewportWidth
		m.NamespacesState.Viewport.Height = maxLines
		right = m.NamespacesState.Viewport.View()
	}
	right = rightStyle.Render(right)

	// Bottom bar with function keys
	funcKeys := []string{
		"[1 - autoload_psr4]",
		"[2 - autoload_files]",
		"[3 - autoload_namespaces]",
		"[q - Quit]",
		"[? - Help]",
	}
	funcKeysText := " "
	spacer := inactiveKeyStyle.Render("  ")
	for i, keyText := range funcKeys {
		var styled string
		switch {
		case i == 0 && m.Mode == ModePSR4:
			styled = activeKeyStyle.Render(keyText)
		case i == 1 && m.Mode == ModeFiles:
			styled = activeKeyStyle.Render(keyText)
		case i == 2 && m.Mode == ModeNamespaces:
			styled = activeKeyStyle.Render(keyText)
		default:
			styled = inactiveKeyStyle.Render(keyText)
		}
		if i > 0 {
			funcKeysText += spacer
		}
		funcKeysText += styled
	}
	row1 := bottomStyle.Width(m.Width).Render(funcKeysText)

	// Filter input (row 2)
	filterPrompt := "/ Filter"
	if m.IsFiltering {
		filterPrompt = "/ Filter: " + m.FilterText + "_"
	} else if m.FilterText != "" {
		filterPrompt = "/ Filter: " + m.FilterText
	}
	row2 := filterStyle.Width(m.Width).Render(filterPrompt)

	bottom := lipgloss.JoinVertical(lipgloss.Left, row1, row2)
	mainView := lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Top, left, right), bottom)

	if m.ShowHelp {
		const popupWidth, popupHeight = 60, 20
		helpContent := renderHelpPopup(m.AppName, m.Version)
		helpPopup := helpPopupStyle.Width(popupWidth).Height(popupHeight).Render(helpContent)
		return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, helpPopup)
	}

	return mainView
}

// visible returns visible items from a slice.
func visible(items []string, offset, max int) []string {
	if offset > len(items) {
		return []string{}
	}
	return items[offset:min(len(items), offset+max)]
}

// renderLeftPaneItems renders items for the left pane with truncation and selection highlighting.
func renderLeftPaneItems(items []string, offset, maxLines, maxItemWidth, selectedIdx, paneWidth int, projectRoot string, isFilesMode bool) string {
	visItems := visible(items, offset, maxLines)
	var result strings.Builder
	for i, item := range visItems {
		displayItem := item
		if isFilesMode {
			if rel, err := filepath.Rel(projectRoot, item); err == nil {
				displayItem = rel
			}
			displayItem = strings.TrimPrefix(displayItem, "vendor/")
		}
		if len(displayItem) > maxItemWidth {
			displayItem = displayItem[:maxItemWidth-len("...")] + "..."
		}
		if i+offset == selectedIdx {
			result.WriteString(selectedItemStyle.Width(paneWidth).Render("  "+displayItem) + "\n")
		} else {
			result.WriteString(fmt.Sprintf("  %s\n", displayItem))
		}
	}
	return strings.TrimSuffix(result.String(), "\n")
}

// listPHPFiles lists PHP files in directories and returns paths relative to projectRoot.
func listPHPFiles(dirs []string, projectRoot string) []string {
	var files []string
	for _, dir := range dirs {
		_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			if filepath.Ext(path) == ".php" {
				rel, err := filepath.Rel(projectRoot, path)
				if err != nil {
					rel = path
				}
				files = append(files, rel)
			}
			return nil
		})
	}
	return files
}

// renderHelpPopup renders the help popup content.
func renderHelpPopup(appName, version string) string {
	leftPane := []string{
		"Left Pane:",
		"  ↑/w       Move up",
		"  ↓/s       Move down",
		"  /         Filter",
	}

	rightPane := []string{
		"Right Pane:",
		"  ↑/k       Scroll up",
		"  ↓/j       Scroll down",
		"  h/a       Scroll left",
		"  l/d       Scroll right",
	}

	global := []string{
		"Global:",
		"  1/F1      autoload_psr4",
		"  2/F2      autoload_files",
		"  3/F3      autoload_namespaces",
		"  q/Ctrl+C  Quit",
		"  ?         Help",
	}

	maxHeight := len(leftPane)
	if len(rightPane) > maxHeight {
		maxHeight = len(rightPane)
	}
	for len(leftPane) < maxHeight {
		leftPane = append(leftPane, "")
	}
	for len(rightPane) < maxHeight {
		rightPane = append(rightPane, "")
	}

	leftText := strings.Join(leftPane, "\n")
	rightText := strings.Join(rightPane, "\n")
	panesText := lipgloss.JoinHorizontal(lipgloss.Top, leftText, strings.Repeat(" ", 4), rightText)
	globalText := strings.Join(global, "\n")

	title := fmt.Sprintf("%s %s", appName, version)
	return strings.Join([]string{title, "Key Bindings", "", panesText, "", globalText, "", "Press ESC or q to close"}, "\n")
}

// findSafeReplacementRange finds safe string positions for replacement that don't split ANSI codes.
func findSafeReplacementRange(s string, visualStart, visualLen int) (int, int) {
	stringStart := 0
	stringEnd := len(s)
	visualCount := 0
	inAnsi := false

	for i, r := range s {
		if r == '\x1b' {
			inAnsi = true
			continue
		}

		if inAnsi {
			if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' {
				inAnsi = false
			}
			continue
		}

		if visualCount == visualStart {
			stringStart = i
		}
		if visualCount == visualStart+visualLen {
			stringEnd = i
			break
		}

		visualCount++
	}

	// Ensure we're not splitting an ANSI code at the start
	for i := stringStart - 1; i >= 0; i-- {
		if s[i] == '\x1b' {
			// We're in an ANSI sequence, move start to after the sequence
			for j := i + 1; j < len(s); j++ {
				if s[j] >= 'A' && s[j] <= 'Z' || s[j] >= 'a' && s[j] <= 'z' {
					stringStart = j + 1
					break
				}
			}
			break
		}
		if s[i] >= 'A' && s[i] <= 'Z' || s[i] >= 'a' && s[i] <= 'z' {
			// Found end of ANSI sequence, we're safe
			break
		}
	}

	return stringStart, stringEnd
}
