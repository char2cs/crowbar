package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ThreadPlacement interface {
	Drop(
		ctx context.Context,
		space string,
		thread domain.ThreadID,
		working domainfolder.Working,
	) error
}
