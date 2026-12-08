package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func endShell(
	st ledger.State,
	id string,
	end ledger.ShellEnding,
) (
	[]ledger.Row,
	error,
) {
	shell, ok := st.ShellOf(id)
	if !ok || !shell.Live() {
		return nil, nil
	}
	row, err := ledger.NewRow(ledger.KindShell, shell.TurnID, shell.Scope, ledger.ShellBody{
		Phase: ledger.ShellEnd, ShellID: id, Status: end.Status, ExitCode: end.ExitCode, Tail: end.Tail, Summary: end.Summary,
	})
	return []ledger.Row{row}, err
}
