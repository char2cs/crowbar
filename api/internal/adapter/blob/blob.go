package blob

import (
	"errors"
	"fmt"
	"os"
)

const privateDirMode os.FileMode = 0o700

var ErrNotFound = errors.New("blob: not found")

func Open(
	root string,
) (
	*Store,
	error,
) {
	if root == "" {
		return nil, errors.New("blob: empty root")
	}
	if err := os.MkdirAll(root, privateDirMode); err != nil {
		return nil, fmt.Errorf("blob: mkdir: %w", err)
	}
	return &Store{root: root}, nil
}
