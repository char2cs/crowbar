package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type MoveEnder interface {
	Quit(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) error
}
