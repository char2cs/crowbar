package message

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
)

type Prompts interface {
	Send(
		ctx context.Context,
		req SendRequest,
	) (
		submission promptview.SubmissionView,
		err error,
	)
	SendQueued(
		ctx context.Context,
		id string,
	) error
	Retract(
		ctx context.Context,
		id string,
		requestID string,
	) (
		result promptview.RetractView,
		err error,
	)
	Unqueue(
		ctx context.Context,
		id string,
		requestID string,
	) (
		result promptview.RetractView,
		err error,
	)
}
