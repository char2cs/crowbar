package queue

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type Queue interface {
	Begin(
		ctx context.Context,
		threadID string,
		requestID string,
		text string,
	) error
	Send(
		ctx context.Context,
		threadID string,
		text string,
		clientRequestID string,
		providerID string,
		chosen *selection.Chat,
	) (
		submission.Submission,
		error,
	)
	Drain(
		ctx context.Context,
		threadID string,
	) (
		sent bool,
		err error,
	)
	Release(
		ctx context.Context,
		threadID string,
	) error
	OnBoot(
		ctx context.Context,
	) error
}
