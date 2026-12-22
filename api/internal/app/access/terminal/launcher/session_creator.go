package launcher

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type SessionCreator interface {
	Create(
		ctx context.Context,
		owner terminal.Owner,
		cwd string,
		profileID string,
	) (
		sessionID string,
		err error,
	)
}
