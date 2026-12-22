package migration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/database"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type RealcopyStore struct {
	Home   home.Home
	Before RealcopyLegacyCounts
}

func OpenRealCopy(
	ctx context.Context,
	source string,
	scratch string,
) (
	copied RealcopyStore,
	err error,
) {
	if err = RefuseProtected(source); err != nil {
		return RealcopyStore{}, err
	}
	root := filepath.Join(scratch, "home")
	if err = os.MkdirAll(root, database.DirMode); err != nil {
		return RealcopyStore{}, fmt.Errorf("realcopy: create %s: %w", root, err)
	}
	if err = cloneStore(ctx, source, root); err != nil {
		return RealcopyStore{}, err
	}
	if copied.Home, err = home.At(root); err != nil {
		return RealcopyStore{}, fmt.Errorf("realcopy: home %s: %w", root, err)
	}
	if copied.Before, err = CountLegacy(ctx, root); err != nil {
		return RealcopyStore{}, err
	}
	return copied, nil
}
