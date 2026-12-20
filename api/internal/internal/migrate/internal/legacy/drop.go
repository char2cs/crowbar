package legacy

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/importer"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const (
	legacyViewFile  = "view.db"
	legacyGitTable  = "repositories"
	dropLegacyTable = "DROP TABLE IF EXISTS " + legacyGitTable
)

type Drop struct {
	Operations importer.Importer
	view       string
}

func (m Drop) Open(
	_ context.Context,
	h home.Home,
) (
	migration.DropSession,
	error,
) {
	m.view = filepath.Join(h.State(), legacyViewFile)
	return m, nil
}

func (m Drop) PutOperation(
	ctx context.Context,
	op domainoperation.Operation,
) error {
	return m.Operations.Import(ctx, op)
}

func (m Drop) DropLegacy(
	ctx context.Context,
) (
	err error,
) {
	if _, statErr := os.Stat(m.view); errors.Is(statErr, fs.ErrNotExist) {
		return nil
	}
	db, err := sqlite.OpenDB(m.view)
	if err != nil {
		return fmt.Errorf("open %s: %w", m.view, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("open %s: %w", m.view, err)
	}
	defer func() { err = errors.Join(err, sqlDB.Close()) }()
	if err = db.WithContext(ctx).Exec(dropLegacyTable).Error; err != nil {
		return fmt.Errorf("drop %s: %w", legacyGitTable, err)
	}
	return nil
}

func (Drop) Close() error {
	return nil
}
