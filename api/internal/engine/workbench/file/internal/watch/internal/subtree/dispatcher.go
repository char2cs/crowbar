package subtree

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

type Dispatcher interface {
	OnTreeChange(
		ctx context.Context,
		report model.Report,
		evt filechange.Event,
	)
}
