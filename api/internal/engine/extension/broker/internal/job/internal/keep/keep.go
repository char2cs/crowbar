package keep

import (
	"fmt"
	"os"
)

const directoryMode = 0o700

func New(
	directory string,
	limit int64,
) (
	shelf Shelf,
	err error,
) {
	if err = os.MkdirAll(directory, directoryMode); err != nil {
		return nil, fmt.Errorf("keep: create %s: %w", directory, err)
	}
	return &cabinet{directory: directory, limit: limit}, nil
}
