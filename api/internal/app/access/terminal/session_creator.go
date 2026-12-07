package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type SessionCreator interface {
	Create(
		ctx context.Context,
		owner workbench.Owner,
		cwd string,
		profileID string,
	) (
		sessionID string,
		err error,
	)
}
