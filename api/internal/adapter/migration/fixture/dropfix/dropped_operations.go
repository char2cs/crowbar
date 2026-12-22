package dropfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type DroppedOperations struct {
	Rows []operation.Operation
	Err  error
}

func (d DroppedOperations) Operations(
	context.Context,
	home.Home,
) (
	[]operation.Operation,
	error,
) {
	return d.Rows, d.Err
}
