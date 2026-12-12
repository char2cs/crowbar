package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ExtensionPaths struct {
	repo *Repository
}

func NewExtensionPaths(
	repo *Repository,
) *ExtensionPaths {
	return &ExtensionPaths{repo: repo}
}

func (e *ExtensionPaths) AllocatePath(
	ctx context.Context,
	owner domain.ExtensionID,
	spaceID string,
	hint string,
	retryOf domainfolder.Key,
) (
	string,
	error,
) {
	return e.repo.Allocate(ctx, spaceID, owner.String(), hint, string(retryOf))
}

func (e *ExtensionPaths) Allocated(
	ctx context.Context,
	owner domain.ExtensionID,
	spaceID string,
	path string,
) (
	bool,
	error,
) {
	return e.repo.Allocated(ctx, spaceID, owner.String(), path)
}
