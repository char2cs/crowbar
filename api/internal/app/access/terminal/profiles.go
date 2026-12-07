package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Profiles interface {
	List(
		ctx context.Context,
	) (
		[]model.TerminalProfileView,
		error,
	)
	Profile(
		ctx context.Context,
		id string,
	) (
		model.TerminalProfileView,
		error,
	)
}
