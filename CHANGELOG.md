# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2025-12-02

### Added
- Initial release
- Three view modes: PSR-4 autoloading, autoload files, and namespaces (PSR-0)
- Interactive split-pane interface for browsing namespaces and files
- Syntax highlighting for PHP files with line numbers
- Real-time filtering of namespaces and files
- File watching that automatically refreshes when autoload files change
- Help popup with key bindings reference
- Item count display on left pane
- Support for horizontal and vertical scrolling in all panes
- Command-line version flag (`-v`, `--version`)
- Cross-platform support (Linux, macOS, Windows)

### Technical Details
- Built with Go 1.25.1+
- Uses Bubble Tea for TUI framework
- Uses Chroma for syntax highlighting
- Uses Lipgloss for styling
- File watching via fsnotify

[0.1.0]: https://github.com/dwjordan/autoloadx/releases/tag/v0.1.0

