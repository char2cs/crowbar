package move

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Ender interface {
	Quit(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) error
}
