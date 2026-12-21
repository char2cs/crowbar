package reviver

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Reviver interface {
	Plan(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		modeldelivery.Plan[*mapping.AliasDescriptor],
		error,
	)
	Launch(
		ctx context.Context,
		held *lease.Hold,
		record modelrecord.Record,
		requestID string,
		text string,
		selection *modelselection.Chat,
		planned modeldelivery.Plan[*mapping.AliasDescriptor],
	) (
		submission.Submission,
		error,
	)
}
