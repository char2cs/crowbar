package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Paths struct {
	repo *folder.Repository
}

func NewPaths(
	repo *folder.Repository,
) *Paths {
	return &Paths{repo: repo}
}

func (e *Paths) AllocatePath(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	hint string,
	retryOf domainfolder.Key,
) (
	string,
	error,
) {
	return e.repo.Allocate(ctx, spaceID, owner.String(), hint, string(retryOf))
}

func (e *Paths) Allocated(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	path string,
) (
	bool,
	error,
) {
	return e.repo.Allocated(ctx, spaceID, owner.String(), path)
}
