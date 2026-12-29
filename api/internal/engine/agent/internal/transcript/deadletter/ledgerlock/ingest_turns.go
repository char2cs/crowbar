package ledgerlock

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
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
		ev canonical.Event,
		raw []byte,
		channel model.Channel,
	) (
		reply []byte,
		held answer.Waiter,
		err error,
	)
}
