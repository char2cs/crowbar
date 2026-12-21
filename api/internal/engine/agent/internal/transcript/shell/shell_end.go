package shell

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func endShell(
	st modelledger.State,
	id string,
	end ledger.ShellEnding,
) (
	[]modelledger.Row,
	error,
) {
	shell, ok := st.ShellOf(id)
	if !ok || !shell.Live() {
		return nil, nil
	}
	row, err := modelledger.NewRow(modelledger.KindShell, shell.TurnID, shell.Scope, session.ShellBody{
		Phase: ledger.ShellEnd, ShellID: id, Status: end.Status, ExitCode: end.ExitCode, Tail: end.Tail, Summary: end.Summary,
	})
	return []modelledger.Row{row}, err
}
