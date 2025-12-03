package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dwjordan/autoloadx/internal/composer"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	appName = "Composer Autoload Explorer"
	version = "0.1.0"
)

func findProjectRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dir := wd
	for {
		vendorComposer := filepath.Join(dir, "vendor", "composer")
		if _, err := os.Stat(vendorComposer); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find vendor/composer directory")
		}
		dir = parent
	}
}

func main() {
	for _, arg := range os.Args[1:] {
		if arg == "-v" || arg == "--version" {
			fmt.Printf("%s %s\n", appName, version)
			os.Exit(0)
		}
	}

	flag.Parse()

	projectRoot, err := findProjectRoot()
	if err != nil {
		fmt.Printf("Error finding project root: %v\n", err)
		os.Exit(1)
	}

	model, err := composer.NewModel(projectRoot, appName, version)
	if err != nil {
		fmt.Printf("Error initializing model: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(model, tea.WithAltScreen())
	if err := p.Start(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
