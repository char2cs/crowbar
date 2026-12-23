package store

import (
	"context"
	"fmt"

	recordpkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

const allocatedBy = "space = ? AND extension = ?"

func (s Store) AllocatedPaths(
	ctx context.Context,
	space string,
	extension string,
) (
	paths []string,
	err error,
) {
	err = s.db.WithContext(ctx).Model(&recordpkg.AllocationRecord{}).
		Where(allocatedBy, space, extension).Order("path").Pluck("path", &paths).Error
	if err != nil {
		return nil, fmt.Errorf("folder store: paths of %s in %s: %w", extension, space, err)
	}
	return paths, nil
}

func (s Store) IsAllocated(
	ctx context.Context,
	space string,
	extension string,
	path string,
) (
	allocated bool,
	err error,
) {
	var held int64
	err = s.db.WithContext(ctx).Model(&recordpkg.AllocationRecord{}).
		Where(allocatedBy, space, extension).Where("path = ?", path).Count(&held).Error
	if err != nil {
		return false, fmt.Errorf("folder store: allocation of %s in %s: %w", path, space, err)
	}
	return held > 0, nil
}
