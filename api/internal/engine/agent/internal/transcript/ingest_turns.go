package transcript

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type IngestTurns interface {
	RecordTelemetry(
		ctx context.Context,
		runner model.Runner,
		agent port.HookAgent,
		raw []byte,
		channel model.Channel,
	) error
	Mark(
		ctx context.Context,
		runner model.Runner,
		row ledger.Row,
	) error
	Dispatch(
		ctx context.Context,
		runner model.Runner,
		agent port.HookAgent,
		ev model.CanonicalEvent,
		raw []byte,
		channel model.Channel,
	) (
		reply []byte,
		ask string,
		err error,
	)
}
