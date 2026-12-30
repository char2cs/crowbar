package access

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrDirectoryGone = problem.New(problem.Conflict, "The directory of this row is gone.")

func presentRow(
	ctx context.Context,
	places spot.Spot,
	folderID string,
) (
	found spot.Placed,
	err error,
) {
	found, err = places.Row(ctx, folderID)
	if err != nil {
		return spot.Placed{}, err
	}
	info, err := os.Stat(found.Root)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.IsDir()) {
		return spot.Placed{}, fmt.Errorf("folder repository: row %s at %s: %w", folderID, found.Root, ErrDirectoryGone)
	}
	if err != nil {
		return spot.Placed{}, fmt.Errorf("folder repository: row %s at %s: %w", folderID, found.Root, err)
	}
	return found, nil
}
