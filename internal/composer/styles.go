package composer

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

// Base styles (without width - width will be set dynamically)
var (
	baseLeftStyle     = lipgloss.NewStyle().Border(lipgloss.NormalBorder())
	baseRightStyle    = lipgloss.NewStyle().Border(lipgloss.NormalBorder())
	bottomStyle       = lipgloss.NewStyle().Background(lipgloss.Color("6")).Foreground(lipgloss.Color("0"))
	filterStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	activeKeyStyle    = lipgloss.NewStyle().Background(lipgloss.Color("4")).Foreground(lipgloss.Color("0"))
	inactiveKeyStyle  = lipgloss.NewStyle().Background(lipgloss.Color("6")).Foreground(lipgloss.Color("0"))
	selectedItemStyle = lipgloss.NewStyle().Background(lipgloss.Color("#1E3A8A")).Foreground(lipgloss.Color("15"))
	helpPopupStyle    = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("4")).
				Padding(1, 2).
				Background(lipgloss.Color("0")).
				Foreground(lipgloss.Color("15"))
)

// Key bindings
type keyMap struct {
	Up             key.Binding
	Down           key.Binding
	Quit           key.Binding
	Filter         key.Binding
	ModePSR4       key.Binding
	ModeFiles      key.Binding
	ModeNamespaces key.Binding
	Enter          key.Binding
	Help           key.Binding
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "w"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "s"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
	),
	Filter: key.NewBinding(
		key.WithKeys("/"),
	),
	ModePSR4: key.NewBinding(
		key.WithKeys("1", "f1"),
	),
	ModeFiles: key.NewBinding(
		key.WithKeys("2", "f2"),
	),
	ModeNamespaces: key.NewBinding(
		key.WithKeys("3", "f3"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
	),
}

// Layout constants
const (
	bottomBarHeight = 2
	borderWidth     = 1
	leftPaneRatio   = 3
	rightPaneRatio  = 5
	minPaneWidth    = 10
	spacingWidth    = 1
	totalSpacing    = 4 // left border + right border + spacing between panes + borders
)
