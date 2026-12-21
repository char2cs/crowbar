package switcher

import (
	"context"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type Switcher interface {
	Send(
		ctx context.Context,
		threadID string,
		text string,
		clientRequestID string,
		provider string,
		selection *modelselection.Chat,
	) (
		modelsubmission.Submission,
		error,
	)
}
