package composer

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// ParseAutoloadPSR4 parses vendor/composer/autoload_psr4.php and returns the PSR-4 map and ordered keys.
func ParseAutoloadPSR4(projectRoot string) (map[string][]string, []string, error) {
	phpScript := `$data = require 'vendor/composer/autoload_psr4.php'; $keys = []; foreach ($data as $key => $value) { $keys[] = $key; } echo json_encode(['map' => $data, 'keys' => $keys]);`

	cmd := exec.Command("php", "-r", phpScript)
	cmd.Dir = projectRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse autoload_psr4.php: %w, output: %s", err, string(output))
	}

	// Trim whitespace
	outputStr := strings.TrimSpace(string(output))
	if outputStr == "" {
		return make(map[string][]string), []string{}, nil
	}

	var result struct {
		Map  map[string][]string `json:"map"`
		Keys []string            `json:"keys"`
	}
	if err := json.Unmarshal([]byte(outputStr), &result); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal PSR-4 map: %w, output: %q", err, outputStr)
	}

	return result.Map, result.Keys, nil
}

// ParseAutoloadFiles parses vendor/composer/autoload_files.php and returns the file list.
// Preserves the order from the PHP file.
func ParseAutoloadFiles(projectRoot string) ([]string, error) {
	phpScript := `$data = require 'vendor/composer/autoload_files.php'; $result = []; foreach ($data as $key => $value) { $result[] = $value; } echo json_encode($result);`

	cmd := exec.Command("php", "-r", phpScript)
	cmd.Dir = projectRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to parse autoload_files.php: %w, output: %s", err, string(output))
	}

	outputStr := strings.TrimSpace(string(output))
	if outputStr == "" {
		return []string{}, nil
	}

	var fileList []string
	if err := json.Unmarshal([]byte(outputStr), &fileList); err != nil {
		return nil, fmt.Errorf("failed to unmarshal file list: %w, output: %q", err, outputStr)
	}

	return fileList, nil
}

// ParseAutoloadNamespaces parses vendor/composer/autoload_namespaces.php and returns the namespace map and ordered keys.
func ParseAutoloadNamespaces(projectRoot string) (map[string][]string, []string, error) {
	phpScript := `$data = require 'vendor/composer/autoload_namespaces.php'; $keys = []; foreach ($data as $key => $value) { $keys[] = $key; } echo json_encode(['map' => $data, 'keys' => $keys]);`

	cmd := exec.Command("php", "-r", phpScript)
	cmd.Dir = projectRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse autoload_namespaces.php: %w, output: %s", err, string(output))
	}

	// Trim whitespace
	outputStr := strings.TrimSpace(string(output))
	if outputStr == "" {
		return make(map[string][]string), []string{}, nil
	}

	var result struct {
		Map  map[string][]string `json:"map"`
		Keys []string            `json:"keys"`
	}
	if err := json.Unmarshal([]byte(outputStr), &result); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal namespaces map: %w, output: %q", err, outputStr)
	}

	return result.Map, result.Keys, nil
}

// ReadFileContent reads a file and returns its content as lines.
func ReadFileContent(filePath string) ([]string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	return lines, nil
}

// FormatFileContentWithLineNumbers formats file content with line numbers and syntax highlighting.
func FormatFileContentWithLineNumbers(lines []string, filePath string) []string {
	if len(lines) == 0 {
		return []string{}
	}

	lexer := lexers.Match(filePath)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	style := styles.Get("monokai")
	if style == nil {
		style = styles.Fallback
	}

	fullText := strings.Join(lines, "\n")
	iterator, err := lexer.Tokenise(nil, fullText)
	if err != nil {
		return formatPlainTextLines(lines)
	}

	formatter := formatters.Get("terminal256")
	if formatter == nil {
		formatter = formatters.Fallback
	}

	var highlighted strings.Builder
	if err := formatter.Format(&highlighted, style, iterator); err != nil {
		return formatPlainTextLines(lines)
	}

	highlightedLines := strings.Split(strings.TrimSuffix(highlighted.String(), "\n"), "\n")
	if len(highlightedLines) != len(lines) {
		return formatPlainTextLines(lines)
	}

	lineNumWidth := len(fmt.Sprintf("%d", len(lines)))
	if lineNumWidth < 2 {
		lineNumWidth = 2
	}
	const (
		darkGray  = "\x1b[38;5;240m"
		reset     = "\x1b[0m"
		separator = "│"
	)
	result := make([]string, len(highlightedLines))
	for i, highlightedLine := range highlightedLines {
		lineNum := i + 1
		result[i] = fmt.Sprintf("%s%*d%s%s %s", darkGray, lineNumWidth, lineNum, separator, reset, highlightedLine)
	}

	return result
}

// formatPlainTextLines formats without syntax highlighting.
func formatPlainTextLines(lines []string) []string {
	lineNumWidth := len(fmt.Sprintf("%d", len(lines)))
	if lineNumWidth < 2 {
		lineNumWidth = 2
	}
	const (
		darkGray  = "\x1b[38;5;240m"
		reset     = "\x1b[0m"
		separator = "│"
	)
	result := make([]string, len(lines))
	for i, line := range lines {
		lineNum := i + 1
		result[i] = fmt.Sprintf("%s%*d%s%s %s", darkGray, lineNumWidth, lineNum, separator, reset, line)
	}
	return result
}

// visualLength calculates the visual width of a string, ignoring ANSI codes
func visualLength(s string) int {
	width := 0
	inAnsi := false

	for _, r := range s {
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

		width++
	}

	return width
}
