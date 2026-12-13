package migration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

const operationsTable = "operations"

type LegacyDropSource struct {
	operations []legacyOperation
	read       bool
}

func NewLegacyDropSource() *LegacyDropSource {
	return &LegacyDropSource{}
}

func (s *LegacyDropSource) Operations(
	ctx context.Context,
	h home.Home,
) (
	operations []legacyOperation,
	err error,
) {
	if s.read {
		return s.operations, nil
	}
	operations, err = readLegacyOperations(ctx, h)
	if err != nil {
		return nil, err
	}
	s.operations, s.read = operations, true
	return operations, nil
}

func readLegacyOperations(
	ctx context.Context,
	h home.Home,
) (
	operations []legacyOperation,
	err error,
) {
	path, err := firstExisting(viewDBPath(h), targetPath(h, operationFile))
	if err != nil || path == "" {
		return nil, err
	}
	db, err := openExistingDB(path)
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, closeExistingDB(db)) }()
	return readRows[legacyOperation](ctx, db, operationsTable, "operations")
}

func firstExisting(
	paths ...string,
) (
	found string,
	err error,
) {
	for _, path := range paths {
		_, statErr := os.Stat(filepath.Clean(path))
		if statErr == nil {
			return path, nil
		}
		if !errors.Is(statErr, os.ErrNotExist) {
			return "", fmt.Errorf("migration: %s: %w", path, statErr)
		}
	}
	return "", nil
}
