package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type SourceSpaceThreads interface {
	Get(
		ctx context.Context,
		id domain.ThreadID,
	) (
		info folder.ThreadInfo,
		err error,
	)
}
