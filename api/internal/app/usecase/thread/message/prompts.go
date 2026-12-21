package message

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Prompts interface {
	Send(
		ctx context.Context,
		req SendRequest,
	) (
		submission model.ThreadPromptSubmissionView,
		err error,
	)
	Retract(
		ctx context.Context,
		id string,
		requestID string,
	) (
		result model.ThreadRetractView,
		err error,
	)
}
