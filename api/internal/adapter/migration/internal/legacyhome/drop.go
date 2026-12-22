package legacyhome

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const operationsTable = "operations"

type drop struct {
	operations []operation.Operation
	read       bool
}

func NewDrop() operation.Source {
	return &drop{}
}

func (s *drop) Operations(
	ctx context.Context,
	h home.Home,
) (
	operations []operation.Operation,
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
	operations []operation.Operation,
	err error,
) {
	path, err := firstExisting(location.ViewPath(h), location.Target(h, location.OperationFile))
	if err != nil || path == "" {
		return nil, err
	}
	db, err := sqlite.OpenExisting(path)
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, location.CloseExisting(db)) }()
	return readRows[operation.Operation](ctx, db, operationsTable, "operations")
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
