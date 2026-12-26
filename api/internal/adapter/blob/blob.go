package blob

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const privateDirMode os.FileMode = 0o700

const IconsTable = "icon_refs"

type blob struct {
	root    string
	refs    sync.RWMutex
	holders []func(
		ctx context.Context,
		refs []string,
	) (
		map[string]bool,
		error,
	)
}

var ErrNotFound = fmt.Errorf("blob: %w", problem.ErrNotFound)

func Open(
	root string,
	holders ...func(
		ctx context.Context,
		refs []string,
	) (
		map[string]bool,
		error,
	),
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
	return &blob{root: root, holders: holders}, nil
}
