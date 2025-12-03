package composer

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

type Mode string

const (
	ModePSR4       Mode = "psr4"
	ModeFiles      Mode = "files"
	ModeNamespaces Mode = "namespaces"
)

// FileChangeMsg is sent when autoload files change on disk
type FileChangeMsg struct {
	FilePath string
}

// ErrorMsg is sent when an error occurs that should be displayed to the user
type ErrorMsg struct {
	Err error
}

// PSR4State holds state specific to PSR4 mode
type PSR4State struct {
	Namespaces         []string
	PSR4Map            map[string][]string
	PSR4Files          []string // Files for selected namespace
	FilteredNamespaces []string // Filtered namespaces for PSR4 mode
	Viewport           viewport.Model
}

// FilesState holds state specific to Files mode
type FilesState struct {
	AutoloadFiles    []string // List of files from autoload_files.php
	FileContent      []string // Content of selected file (raw)
	FormattedContent []string // Formatted content with syntax highlighting and line numbers
	CurrentFilePath  string   // Path of currently displayed file
	FilteredFiles    []string // Filtered files for Files mode
	Viewport         viewport.Model
}

// NamespacesState holds state specific to Namespaces mode (PSR-0)
type NamespacesState struct {
	NamespacesMap          map[string][]string // Namespace -> directories
	NamespacesKeys         []string            // Sorted namespace keys
	FilteredNamespacesPSR0 []string            // Filtered namespaces for Namespaces mode
	Viewport               viewport.Model
}

type Model struct {
	Mode Mode

	// Mode-specific state
	PSR4State       PSR4State
	FilesState      FilesState
	NamespacesState NamespacesState

	// Selection state
	SelectedLeft  int
	LeftOffset    int
	SelectedRight int
	RightOffset   int

	// File paths
	ProjectRoot string

	Width, Height int

	FilterText  string
	IsFiltering bool
	ShowHelp    bool
	AppName     string
	Version     string
}

func NewModel(projectRoot, appName, version string) (Model, error) {
	psr4Map, namespaces, err := ParseAutoloadPSR4(projectRoot)
	if err != nil {
		return Model{}, fmt.Errorf("failed to parse autoload_psr4.php: %w", err)
	}

	autoloadFiles, err := ParseAutoloadFiles(projectRoot)
	if err != nil {
		return Model{}, fmt.Errorf("failed to parse autoload_files.php: %w", err)
	}

	namespacesMap, namespacesKeys, err := ParseAutoloadNamespaces(projectRoot)
	if err != nil {
		return Model{}, fmt.Errorf("failed to parse autoload_namespaces.php: %w", err)
	}
	newViewport := func() viewport.Model {
		v := viewport.New(0, 0)
		v.SetHorizontalStep(4)
		v.KeyMap.Up = key.NewBinding(key.WithKeys("up", "k"))
		v.KeyMap.Down = key.NewBinding(key.WithKeys("down", "j"))
		v.KeyMap.Left = key.NewBinding(key.WithKeys("left", "h", "a"))
		v.KeyMap.Right = key.NewBinding(key.WithKeys("right", "l", "d"))
		return v
	}
	psr4Viewport := newViewport()
	fileViewport := newViewport()
	namespacesViewport := newViewport()

	var psr4Files []string
	if len(namespaces) > 0 {
		ns := namespaces[0]
		dirs, ok := psr4Map[ns]
		if ok {
			psr4Files = listPHPFiles(dirs, projectRoot)
			if len(psr4Files) == 0 {
				psr4Files = []string{"(no PHP files found)"}
			}
		} else {
			psr4Files = []string{"(namespace not found)"}
		}
		psr4Viewport.SetContent(padContentRight(strings.Join(psr4Files, "\n")))
	} else {
		psr4Files = []string{"(no namespaces)"}
		psr4Viewport.SetContent(padContentRight("(no namespaces)"))
	}

	model := Model{
		Mode: ModePSR4,
		PSR4State: PSR4State{
			Namespaces:         namespaces,
			PSR4Map:            psr4Map,
			PSR4Files:          psr4Files,
			FilteredNamespaces: namespaces,
			Viewport:           psr4Viewport,
		},
		FilesState: FilesState{
			AutoloadFiles: autoloadFiles,
			FilteredFiles: autoloadFiles,
			Viewport:      fileViewport,
		},
		NamespacesState: NamespacesState{
			NamespacesMap:          namespacesMap,
			NamespacesKeys:         namespacesKeys,
			FilteredNamespacesPSR0: namespacesKeys,
			Viewport:               namespacesViewport,
		},
		ProjectRoot: projectRoot,
		AppName:     appName,
		Version:     version,
	}
	return model, nil
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.WindowSize(),
		m.PSR4State.Viewport.Init(),
		m.FilesState.Viewport.Init(),
		m.NamespacesState.Viewport.Init(),
		watchAutoloadFiles(m.ProjectRoot),
	)
}

// getCurrentFilteredItems returns the currently filtered items based on mode
func (m Model) getCurrentFilteredItems() []string {
	switch m.Mode {
	case ModePSR4:
		return m.PSR4State.FilteredNamespaces
	case ModeFiles:
		return m.FilesState.FilteredFiles
	case ModeNamespaces:
		return m.NamespacesState.FilteredNamespacesPSR0
	default:
		return []string{}
	}
}
