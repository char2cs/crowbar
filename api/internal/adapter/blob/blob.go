package blob

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const privateDirMode os.FileMode = 0o700

type blob struct {
	root string
	refs sync.RWMutex
}

var ErrNotFound = fmt.Errorf("blob: %w", problem.ErrNotFound)

func Open(
	root string,
) (
	Store,
	error,
) {
	if root == "" {
		return nil, errors.New("blob: empty root")
	}
	if err := os.MkdirAll(root, privateDirMode); err != nil {
		return nil, fmt.Errorf("blob: mkdir: %w", err)
	}
	return &blob{root: root}, nil
}
