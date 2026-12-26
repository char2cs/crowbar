package importer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
)

type Deps struct {
	Thread interface {
		Import(ctx context.Context, spec creation.ImportSpec) (record.Record, error)
		Mint(ctx context.Context, spec creator.Spec) (record.Record, error)
	}
}
