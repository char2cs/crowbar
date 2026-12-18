package legacydb

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func ReadDir(dir string) (
	[]os.DirEntry,
	error,
) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("chatledger: read %s: %w", dir, err)
	}
	return entries, nil
}
