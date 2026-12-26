package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Destination interface {
	Open(ctx context.Context, h home.Home) (placement.Session, error)
}
