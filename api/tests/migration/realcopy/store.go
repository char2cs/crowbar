package realcopy

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/realcopy/internal/guard"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/database"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Store struct {
	Home   home.Home
	Before LegacyCounts
}

func Open(
	ctx context.Context,
	source string,
	scratch string,
) (
	copied Store,
	err error,
) {
	if err = guard.RefuseProtected(source); err != nil {
		return Store{}, err
	}
	root := filepath.Join(scratch, "home")
	if err = os.MkdirAll(root, database.DirMode); err != nil {
		return Store{}, fmt.Errorf("realcopy: create %s: %w", root, err)
	}
	if err = cloneStore(ctx, source, root); err != nil {
		return Store{}, err
	}
	if copied.Home, err = home.At(root); err != nil {
		return Store{}, fmt.Errorf("realcopy: home %s: %w", root, err)
	}
	if copied.Before, err = CountLegacy(ctx, root); err != nil {
		return Store{}, err
	}
	return copied, nil
}
