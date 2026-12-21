package relay

import (
	"context"

	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type Sender interface {
	Send(
		ctx context.Context,
		sending Request,
	) (
		submission modelsubmission.Submission,
		handled bool,
		err error,
	)
}
