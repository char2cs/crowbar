package allowlist

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	entrySeparator = "\x00"
	fieldCount     = 2
)

var ErrMalformed = errors.New("allowlist line needs a file and an identifier")

func Load(path string) (
	set Set,
	err error,
) {
	if path == "" {
		return Set{}, nil
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return Set{}, fmt.Errorf("allowlist: %w", err)
	}
	set, err = Parse(string(data))
	if err != nil {
		return Set{}, fmt.Errorf("allowlist %s: %w", path, err)
	}
	return set, nil
}

func Parse(text string) (
	set Set,
	err error,
) {
	entries := make(map[string]bool)
	for number, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != fieldCount {
			return Set{}, fmt.Errorf("line %d: %w", number+1, ErrMalformed)
		}
		entries[fields[0]+entrySeparator+fields[1]] = true
	}
	return Set{entries: entries}, nil
}
