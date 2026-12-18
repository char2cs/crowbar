package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type MoveEnder interface {
	Quit(
		ctx context.Context,
		runner session.Runner,
		cause string,
	) error
}
