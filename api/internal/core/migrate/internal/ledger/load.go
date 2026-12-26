package ledger

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

var errCorrupt = errors.New("migrate: ledger is corrupt")

func Read(
	path string,
) (
	[]Record,
	error,
) {
	img, err := load(path)
	return img.records, err
}

func load(
	path string,
) (
	img image,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return image{absent: true}, nil
	}
	if err != nil {
		return image{}, fmt.Errorf("migrate: ledger: read %s: %w", path, err)
	}
	img = image{size: int64(len(raw))}
	rest := raw
	for lineNo := 1; len(rest) > 0; lineNo++ {
		text, after, terminated := bytes.Cut(rest, []byte{'\n'})
		if !terminated {
			break
		}
		r, err := parse(text)
		if err != nil {
			return image{}, fmt.Errorf("%w: %s: line %d: %w", errCorrupt, path, lineNo, err)
		}
		img.records = append(img.records, r)
		img.intact += int64(len(text)) + 1
		rest = after
	}
	return img, nil
}

func parse(
	text []byte,
) (
	r Record,
	err error,
) {
	if err = json.Unmarshal(text, &r); err != nil {
		return Record{}, err
	}
	if r.Kind == "" {
		return Record{}, errors.New("record has no kind")
	}
	return r, nil
}
