package shell

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func PromptShellRows(
	st modelledger.State,
	shells []canonical.ShellEvent,
) (
	rows []modelledger.Row,
	err error,
) {
	for _, shell := range shells {
		got, err := promptShellRow(st, shell)
		if err != nil {
			return nil, err
		}
		rows = append(rows, got...)
	}
	return rows, nil
}

func promptShellRow(
	st modelledger.State,
	shell canonical.ShellEvent,
) (
	[]modelledger.Row,
	error,
) {
	status := cmp.Or(shell.Status, statusOfExit(shell.ExitCode))
	if status == "" {
		return noteShell(st, shell)
	}
	if !ledger.ShellStatusEnds(status) {
		status = ledger.ShellFinished
	}
	return endShell(st, shell.ID, ledger.ShellEnding{Status: status, ExitCode: shell.ExitCode, Summary: shell.Summary})
}

func statusOfExit(
	code *int,
) string {
	switch {
	case code == nil:
		return ""
	case *code == 0:
		return ledger.ShellFinished
	}
	return ledger.ShellFailed
}

func noteShell(
	st modelledger.State,
	shell canonical.ShellEvent,
) (
	[]modelledger.Row,
	error,
) {
	known, ok := st.ShellOf(shell.ID)
	line := ledger.ShellTail(cmp.Or(shell.Note, shell.Summary))
	idle := !ok || !known.Live()
	if idle || line == "" {
		return nil, nil
	}
	row, err := modelledger.NewRow(modelledger.KindShell, known.TurnID, known.Scope, session.ShellBody{
		Phase: ledger.ShellNote, ShellID: shell.ID, Tail: line,
	})
	return []modelledger.Row{row}, err
}

func UnreportedShellRows(
	st modelledger.State,
	report *subagent.TaskReport,
) (
	rows []modelledger.Row,
	err error,
) {
	if report == nil {
		return nil, nil
	}
	for _, id := range st.LiveShells() {
		if shell, _ := st.ShellOf(id); shell.Scope == "" || slices.Contains(report.Running, id) {
			continue
		}
		ended, err := endShell(st, id, ledger.ShellEnding{Status: ledger.ShellFinished})
		if err != nil {
			return nil, err
		}
		rows = append(rows, ended...)
	}
	return rows, nil
}
