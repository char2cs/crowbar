package legacyworld

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type opener[S any] struct {
	session S
}

func (o opener[S]) Open(
	context.Context,
	home.Home,
) (
	S,
	error,
) {
	return o.session, nil
}
