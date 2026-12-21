package importer

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"
)

type Importer interface {
	Import(
		ctx context.Context,
		spec creation.ImportSpec,
	) (
		modelrecord.Record,
		error,
	)
}
