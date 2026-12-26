package relay

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type Sender interface {
	Send(
		ctx context.Context,
		sending submission.Request[*mapping.AliasDescriptor],
	) (
		sent submission.Submission,
		handled bool,
		err error,
	)
}
