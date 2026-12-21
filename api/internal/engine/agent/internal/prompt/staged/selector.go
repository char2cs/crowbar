package staged

import (
	"context"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

type Selector interface {
	Set(
		ctx context.Context,
		threadID string,
		modelID string,
		effort string,
	) error
	Commit(
		ctx context.Context,
		threadID string,
		selection *modelselection.Chat,
	) error
	Validate(
		ctx context.Context,
		threadID string,
		provider string,
		selection *modelselection.Chat,
	) error
}
