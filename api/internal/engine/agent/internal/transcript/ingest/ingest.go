package ingest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/commit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/draft"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/held"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Ingest interface {
	ForgetChat(
		chatID string,
	)
	ArmManualCompaction(
		chatID string,
	)
	Commit(
		ctx context.Context,
		chatID string,
		runnerID string,
		ev model.CanonicalEvent,
		src row.Source,
		refs payload.Refs,
	) (
		row.Effects,
		error,
	)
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
	Mark(
		ctx context.Context,
		runner model.Runner,
		row ledger.Row,
	) error

	MatchTerminalNotice(
		ctx context.Context,
		providerID string,
		screen string,
	) (
		model.TerminalNotice,
		bool,
	)
	MatchTerminalPrompt(
		ctx context.Context,
		providerID string,
		screen string,
	) (
		model.TerminalPrompt,
		bool,
	)
	FailTurnOnNotice(
		ctx context.Context,
		runner model.Runner,
		notice model.TerminalNotice,
	)
	Snapshot(
		chatID string,
		st ledger.State,
	) []ledger.FeedDelta

	ExitRows(
		st ledger.State,
		chatID string,
		runnerID string,
	) (
		[]ledger.Row,
		error,
	)
	LiveDiff(
		chatID string,
		runnerID string,
	) string

	Retire(
		ctx context.Context,
		chatID string,
		runnerID string,
	)
	RecordTelemetry(
		ctx context.Context,
		runner model.Runner,
		agent port.HookAgent,
		raw []byte,
		channel model.Channel,
	) error

	ForgetTelemetry(
		ctx context.Context,
		chatID string,
	)
	Telemetry(
		chatID string,
	) (
		model.Telemetry,
		bool,
	)
}

type ingest struct {
	deps    Deps
	drafts  draft.RowDrafts
	manual  commit.IngestManual
	unbound held.Held
}

func NewIngest(
	deps Deps,
) Ingest {
	return &ingest{
		deps:    deps,
		drafts:  draft.NewRowDrafts(),
		manual:  commit.NewIngestManual(),
		unbound: held.NewHeld(),
	}
}

func (r *ingest) ForgetChat(
	chatID string,
) {
	r.drafts.ForgetChat(chatID)
	r.manual.Consume(chatID)
	r.unbound.Release(chatID)
}

func (r *ingest) ArmManualCompaction(
	chatID string,
) {
	r.manual.Arm(chatID)
}
