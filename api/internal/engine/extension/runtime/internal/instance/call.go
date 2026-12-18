package instance

import (
	"context"
	"errors"

	witguest "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/guest"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

var ErrUnknownExport = errors.New("unknown guest export")

const (
	exportActivate   = "activate"
	exportDeactivate = "deactivate"
	exportMigrate    = "migrate"
	exportOnEvent    = "on-event"
	exportSlot       = "slot"
	exportAction     = "action"
	exportMcpCall    = "mcp-call"
	exportServe      = "serve"
)

type instanceCall func(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
)

func guestCallFor(
	export string,
) (
	call instanceCall,
	found bool,
) {
	switch export {
	case exportActivate:
		return callActivate, true
	case exportDeactivate:
		return callDeactivate, true
	case exportMigrate:
		return callMigrate, true
	case exportOnEvent:
		return callOnEvent, true
	case exportSlot:
		return callSlot, true
	case exportAction:
		return callAction, true
	case exportMcpCall:
		return callMcpCall, true
	case exportServe:
		return callServe, true
	}
	return nil, false
}

func callActivate(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
) {
	reader := newInstanceArgs(args)
	value := take[wittypes.Context](reader)
	if err = reader.finish(); err != nil {
		return nil, err
	}
	result, err := guest.Activate(ctx, value)
	return []any{result}, err
}

func callDeactivate(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
) {
	if err = newInstanceArgs(args).finish(); err != nil {
		return nil, err
	}
	return []any{}, guest.Deactivate(ctx)
}

func callMigrate(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
) {
	reader := newInstanceArgs(args)
	fromVersion := take[uint32](reader)
	if err = reader.finish(); err != nil {
		return nil, err
	}
	result, err := guest.Migrate(ctx, fromVersion)
	return []any{result}, err
}

func callOnEvent(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
) {
	reader := newInstanceArgs(args)
	id := take[string](reader)
	name := take[string](reader)
	payload := take[string](reader)
	value := take[wittypes.Context](reader)
	if err = reader.finish(); err != nil {
		return nil, err
	}
	result, err := guest.OnEvent(ctx, id, name, payload, value)
	return []any{result}, err
}

func callSlot(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
) {
	reader := newInstanceArgs(args)
	surface := take[string](reader)
	contexts := take[[]wittypes.Context](reader)
	if err = reader.finish(); err != nil {
		return nil, err
	}
	result, err := guest.Slot(ctx, surface, contexts)
	return []any{result}, err
}

func callAction(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
) {
	reader := newInstanceArgs(args)
	id := take[string](reader)
	value := take[wittypes.Context](reader)
	values := take[string](reader)
	if err = reader.finish(); err != nil {
		return nil, err
	}
	result, err := guest.Action(ctx, id, value, values)
	return []any{result}, err
}

func callMcpCall(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
) {
	reader := newInstanceArgs(args)
	name := take[string](reader)
	arguments := take[string](reader)
	value := take[wittypes.Context](reader)
	if err = reader.finish(); err != nil {
		return nil, err
	}
	result, err := guest.McpCall(ctx, name, arguments, value)
	return []any{result}, err
}

func callServe(
	ctx context.Context,
	guest witguest.Exports,
	args []any,
) (
	results []any,
	err error,
) {
	reader := newInstanceArgs(args)
	iface := take[string](reader)
	function := take[string](reader)
	arguments := take[string](reader)
	value := take[wittypes.Context](reader)
	if err = reader.finish(); err != nil {
		return nil, err
	}
	result, err := guest.Serve(ctx, iface, function, arguments, value)
	return []any{result}, err
}
