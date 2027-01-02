package lead

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type Lead interface {
	Lead(
		ctx context.Context,
		sending submission.Request[*mapping.AliasDescriptor],
	) (
		note string,
		err error,
	)
}
