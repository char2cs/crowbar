package inflight

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	markerClean   = "clean"
	markerRunning = "running"
	RunFileMode   = 0o600
	tempSuffix    = ".tmp"
)

type Marker struct {
	Clean bool
	IDs   []domain.ExtensionID
}

func ReadMarker(
	root *os.Root,
) (
	marker Marker,
	err error,
) {
	data, err := root.ReadFile(InflightFile)
	if errors.Is(err, fs.ErrNotExist) {
		return Marker{Clean: true}, nil
	}
	if err != nil {
		return Marker{}, fmt.Errorf("read marker: %s: %w", InflightFile, err)
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return Marker{}, nil
	}
	marker.Clean = fields[0] == markerClean
	for _, field := range fields[1:] {
		marker.IDs = append(marker.IDs, domain.ExtensionID(field))
	}
	return marker, nil
}

func WriteMarker(
	root *os.Root,
	marker Marker,
) error {
	state := markerRunning
	if marker.Clean {
		state = markerClean
	}
	var out bytes.Buffer
	out.WriteString(state + "\n")
	for _, id := range slices.Sorted(slices.Values(marker.IDs)) {
		out.WriteString(string(id) + "\n")
	}
	return WriteAtomic(root, InflightFile, out.Bytes())
}

func WriteAtomic(
	root *os.Root,
	name string,
	data []byte,
) error {
	tmpName := name + tempSuffix
	if err := root.WriteFile(tmpName, data, RunFileMode); err != nil {
		return fmt.Errorf("write file: %s: %w", name, errors.Join(err, root.Remove(tmpName)))
	}
	if err := root.Rename(tmpName, name); err != nil {
		return fmt.Errorf("write file: %s: %w", name, errors.Join(err, root.Remove(tmpName)))
	}
	return nil
}
