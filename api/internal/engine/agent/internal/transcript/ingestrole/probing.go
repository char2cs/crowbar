package ingestrole

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Probing interface {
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
	Telemetry(
		chatID string,
	) (
		model.Telemetry,
		bool,
	)
}
