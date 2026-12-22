package terminal

import (
	"context"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type SessionCreator interface {
	Create(
		ctx context.Context,
		owner domainterminal.Owner,
		cwd string,
		profileID string,
	) (
		sessionID string,
		err error,
	)
}
