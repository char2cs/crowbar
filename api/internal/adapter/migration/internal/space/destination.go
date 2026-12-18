package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/spaceplan"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Destination interface {
	Open(ctx context.Context, h home.Home) (spaceplan.Session, error)
}
