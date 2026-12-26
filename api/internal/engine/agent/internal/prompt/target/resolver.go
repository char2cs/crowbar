package target

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type Resolver interface {
	Resolve(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		submission.Target[*mapping.AliasDescriptor],
		error,
	)
}
