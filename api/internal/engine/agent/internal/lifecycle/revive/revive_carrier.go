package revive

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Carrier[D any] interface {
	Plan(
		ctx context.Context,
		record modelrecord.Record,
		providerID string,
	) (
		D,
		error,
	)
	Launch(
		ctx context.Context,
		hold *lease.Hold,
		record modelrecord.Record,
		delivery D,
		request Request,
	) (
		submission.Submission,
		error,
	)
}
