package control

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type Endings interface {
	MarkEnding(
		runner session.Runner,
		cause string,
	) (
		retiring bool,
	)
	EndMarked(
		ctx context.Context,
		runner session.Runner,
	) error
}
