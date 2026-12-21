package turn

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/shell"
)

func mapPrompt(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	if ev.Subagent != nil {
		return nil, nil
	}
	return OpenProviderTurn(st, ev.TurnID, src)
}

func MapPromptEvent(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	_ ingest.Refs,
) (
	rows []modelledger.Row,
	fx ingest.Effects,
	err error,
) {
	rows, err = mapPrompt(st, ev, src)
	if err == nil && ev.Subagent == nil {
		var ended []modelledger.Row
		ended, err = shell.PromptShellRows(st, ev.Shells)
		rows = append(rows, ended...)
	}
	if len(rows) > 0 && src.Prompt.Origin == ledger.OriginProvider {
		fx.Title = src.Prompt.Text
	}
	return rows, fx, err
}
