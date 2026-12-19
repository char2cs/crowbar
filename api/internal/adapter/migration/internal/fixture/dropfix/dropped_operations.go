package dropfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyoperation"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type DroppedOperations struct {
	Rows []legacyoperation.Operation
	Err  error
}

func (d DroppedOperations) Operations(
	context.Context,
	home.Home,
) (
	[]legacyoperation.Operation,
	error,
) {
	return d.Rows, d.Err
}
