package carrier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Carrier interface {
	Launch(
		ctx context.Context,
		held lease.Hold,
		sending submission.Request[*mapping.AliasDescriptor],
		planned modeldelivery.Plan[*mapping.AliasDescriptor],
	) (
		submission.Submission,
		error,
	)
	Commit(
		ctx context.Context,
		threadID string,
		requestID string,
		runnerID string,
	) (
		result submission.Submission,
		err error,
	)
}
