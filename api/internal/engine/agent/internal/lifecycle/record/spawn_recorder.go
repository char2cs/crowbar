package record

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

type SpawnRecorder interface {
	Record(
		ctx context.Context,
		runner model.Runner,
		resumeID string,
		staged *modelselection.Selection,
	) error
}
