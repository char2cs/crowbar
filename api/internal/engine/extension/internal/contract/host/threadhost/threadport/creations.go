package threadport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Creations interface {
	CreatedThread(
		ctx context.Context,
		id domain.ThreadID,
	) bool

	RecordThread(
		ctx context.Context,
		id domain.ThreadID,
	)
}
