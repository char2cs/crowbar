package exporter

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Actions interface {
	Action(
		ctx context.Context,
		id string,
		built model.Context,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
	Prepare(
		ctx context.Context,
		id string,
		built model.Context,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
	OnEvent(
		ctx context.Context,
		id string,
		name string,
		payload string,
		built model.Context,
	) (
		err error,
	)
}
