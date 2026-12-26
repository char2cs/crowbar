package gomod

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	fileName      = "go.mod"
	moduleKeyword = "module"
	replaceMarker = "=>"
	localPrefix   = "."
	commentMarker = "//"
	quoteChars    = "\"`"
)

var ErrNoModule = errors.New("go.mod declares no module")

func Module(dir string) (
	module string,
	err error,
) {
	lines, err := read(dir)
	if err != nil {
		return "", err
	}
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == moduleKeyword {
			return strings.Trim(fields[1], quoteChars), nil
		}
	}
	return "", fmt.Errorf("%s: %w", filepath.Join(dir, fileName), ErrNoModule)
}

func LocalReplaces(dir string) (
	replaces []Local,
	err error,
) {
	lines, err := read(dir)
	if err != nil {
		return nil, err
	}
	for index, line := range lines {
		_, target, found := strings.Cut(line, replaceMarker)
		fields := strings.Fields(target)
		isLocal := found && len(fields) > 0 && strings.HasPrefix(fields[0], localPrefix)
		if isLocal {
			replaces = append(replaces, Local{Line: index + 1, Path: strings.Trim(fields[0], quoteChars)})
		}
	}
	return replaces, nil
}

func read(dir string) (
	lines []string,
	err error,
) {
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, fileName)))
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	for line := range strings.Lines(string(data)) {
		text, _, _ := strings.Cut(line, commentMarker)
		lines = append(lines, strings.TrimSpace(text))
	}
	return lines, nil
}
