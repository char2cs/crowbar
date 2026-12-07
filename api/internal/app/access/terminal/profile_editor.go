package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type ProfileEditor interface {
	Create(
		ctx context.Context,
		profile model.TerminalProfileView,
	) (
		model.TerminalProfileView,
		error,
	)
	Update(
		ctx context.Context,
		profile model.TerminalProfileView,
	) (
		model.TerminalProfileView,
		error,
	)
	Delete(
		ctx context.Context,
		id string,
	) error
}
