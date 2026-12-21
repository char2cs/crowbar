package sender

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Sender interface {
	Send(
		ctx context.Context,
		threadID string,
		text string,
		clientRequestID string,
	) (
		submission.Submission,
		error,
	)
	Held(
		ctx context.Context,
		held lease.Hold,
		threadID string,
		text string,
		clientRequestID string,
		admit submission.Admit,
	) (
		submission.Submission,
		error,
	)
}
