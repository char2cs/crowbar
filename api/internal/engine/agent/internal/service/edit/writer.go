package edit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
)

type Writer interface {
	Create(
		ctx context.Context,
		spec creator.Spec,
	) (
		record.Record,
		error,
	)
	Start(
		ctx context.Context,
		id string,
	) (
		record.Record,
		error,
	)
	Fail(
		ctx context.Context,
		id string,
		reason string,
	) (
		record.Record,
		error,
	)
	Retry(
		ctx context.Context,
		id string,
	) (
		record.Record,
		error,
	)
	Stop(
		ctx context.Context,
		id string,
	) error
	Delete(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
	DeleteUnless(
		ctx context.Context,
		id string,
		keep func(context.Context, string) (bool, error),
	) (
		bool,
		error,
	)
	Rename(
		ctx context.Context,
		id string,
		title string,
		source string,
	) error
	SetSelection(
		ctx context.Context,
		id string,
		model string,
		effort string,
	) error
	SetSurface(
		ctx context.Context,
		id string,
		surface string,
	) (
		terminalSessionID string,
		err error,
	)
	SetPermissionLevel(
		ctx context.Context,
		id string,
		level string,
	) error
}
