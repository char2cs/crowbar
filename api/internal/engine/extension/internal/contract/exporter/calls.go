package exporter

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Calls interface {
	Serve(
		ctx context.Context,
		iface string,
		function string,
		args string,
		built model.Context,
	) (
		result string,
		err error,
	)
	Slot(
		ctx context.Context,
		surface string,
		builts []model.Context,
	) (
		items [][]wittypes.SlotItem,
		err error,
	)
	McpCall(
		ctx context.Context,
		name string,
		args string,
		built model.Context,
	) (
		outcome wittypes.ToolOutcome,
		err error,
	)
}
