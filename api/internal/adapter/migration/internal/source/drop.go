package source

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyoperation"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const operationsTable = "operations"

type Drop struct {
	operations []legacyoperation.Operation
	read       bool
}

func NewDrop() *Drop {
	return &Drop{}
}

func (s *Drop) Operations(
	ctx context.Context,
	h home.Home,
) (
	operations []legacyoperation.Operation,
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
	operations []legacyoperation.Operation,
	err error,
) {
	path, err := firstExisting(viewdb.Path(h), place.Target(h, place.OperationFile))
	if err != nil || path == "" {
		return nil, err
	}
	db, err := viewdb.OpenExisting(path)
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, viewdb.CloseExisting(db)) }()
	return readRows[legacyoperation.Operation](ctx, db, operationsTable, "operations")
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
