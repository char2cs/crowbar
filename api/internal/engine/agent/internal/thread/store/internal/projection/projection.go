package projection

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
)

type Projection interface {
	Project(
		ctx context.Context,
		tx asynxModels.Tx,
		evt asynxModels.Event[record.Record],
	) error
}
