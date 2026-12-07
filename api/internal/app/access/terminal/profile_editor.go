package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type ProfileEditor interface {
	Create(
		ctx context.Context,
		profile workbench.Profile,
	) (
		workbench.Profile,
		error,
	)
	Update(
		ctx context.Context,
		profile workbench.Profile,
	) (
		workbench.Profile,
		error,
	)
	Delete(
		ctx context.Context,
		id string,
	) error
}
