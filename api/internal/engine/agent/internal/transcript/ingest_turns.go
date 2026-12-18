package transcript

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type IngestTurns interface {
	RecordTelemetry(
		ctx context.Context,
		runner session.Runner,
		agent port.HookAgent,
		raw []byte,
		channel session.Channel,
	) error
	Mark(
		ctx context.Context,
		runner session.Runner,
		row ledger.Row,
	) error
	Dispatch(
		ctx context.Context,
		runner session.Runner,
		agent port.HookAgent,
		ev canonical.Event,
		raw []byte,
		channel session.Channel,
	) (
		reply []byte,
		ask string,
		err error,
	)
}
