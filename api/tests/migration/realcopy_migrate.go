package migration

import (
	"context"
	"errors"
	"fmt"

	importer "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func (c RealcopyStore) Migrate(
	ctx context.Context,
	version string,
) (
	err error,
) {
	session, err := importer.Begin(ctx, c.Home, migrate.Options{Version: version})
	if err != nil {
		return fmt.Errorf("realcopy: begin: %w", err)
	}
	defer func() { err = errors.Join(err, session.Close()) }()
	impls := importer.Impls()
	if err = session.RunPreOpen(ctx, impls); err != nil {
		return fmt.Errorf("realcopy: pre-open: %w", err)
	}
	if err = session.RunPostOpen(ctx, impls); err != nil {
		return fmt.Errorf("realcopy: post-open: %w", err)
	}
	return nil
}
