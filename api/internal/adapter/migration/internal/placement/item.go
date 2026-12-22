package placement

import (
	"context"

	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Item struct {
	Key    string
	Counts migratetally.Counts
	Put    func(ctx context.Context, session Session) error
}
