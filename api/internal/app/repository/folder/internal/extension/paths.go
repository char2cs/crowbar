package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/query"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Paths struct {
	writer *command.Writer
	reads  *query.Reads
}

func NewPaths(
	writer *command.Writer,
	reads *query.Reads,
) *Paths {
	return &Paths{writer: writer, reads: reads}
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
	return e.writer.Allocate(ctx, spaceID, owner.String(), hint, string(retryOf))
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
	return e.reads.Allocated(ctx, spaceID, owner.String(), path)
}
