package containment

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
	runFileMode   = 0o600
	tempSuffix    = ".tmp"
)

type InflightMarker struct {
	Clean bool
	IDs   []domain.ExtensionID
}

func ReadInflightMarker(
	root *os.Root,
) (
	marker InflightMarker,
	err error,
) {
	data, err := root.ReadFile(InflightFile)
	if errors.Is(err, fs.ErrNotExist) {
		return InflightMarker{Clean: true}, nil
	}
	if err != nil {
		return InflightMarker{}, fmt.Errorf("read marker: %s: %w", InflightFile, err)
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return InflightMarker{}, nil
	}
	marker.Clean = fields[0] == markerClean
	for _, field := range fields[1:] {
		marker.IDs = append(marker.IDs, domain.ExtensionID(field))
	}
	return marker, nil
}

func WriteInflightMarker(
	root *os.Root,
	marker InflightMarker,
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
	return writeAtomic(root, InflightFile, out.Bytes())
}

func writeAtomic(
	root *os.Root,
	name string,
	data []byte,
) error {
	tmpName := name + tempSuffix
	if err := root.WriteFile(tmpName, data, runFileMode); err != nil {
		return fmt.Errorf("write file: %s: %w", name, errors.Join(err, root.Remove(tmpName)))
	}
	if err := root.Rename(tmpName, name); err != nil {
		return fmt.Errorf("write file: %s: %w", name, errors.Join(err, root.Remove(tmpName)))
	}
	return nil
}
