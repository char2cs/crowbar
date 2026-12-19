package spaceplan

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type Item struct {
	Key    string
	Counts migrate.Counts
	Put    func(ctx context.Context, session Session) error
}
