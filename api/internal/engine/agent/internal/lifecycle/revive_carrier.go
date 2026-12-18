package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type ReviveCarrier[D any] interface {
	Plan(
		ctx context.Context,
		record threadrecord.Record,
		providerID string,
	) (
		D,
		error,
	)
	Launch(
		ctx context.Context,
		hold *threadhold.Hold,
		record threadrecord.Record,
		delivery D,
		request ReviveRequest,
	) (
		submission.Submission,
		error,
	)
}
