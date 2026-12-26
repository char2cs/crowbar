package turn

import (
	"cmp"
	"slices"

	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func endShell(
	st modelledger.State,
	id string,
	end ledgershell.Ending,
) (
	[]modelledger.Row,
	error,
) {
	shell, ok := st.ShellOf(id)
	if !ok || !shell.Live() {
		return nil, nil
	}
	row, err := modelledger.NewRow(modelledger.KindShell, shell.TurnID, shell.Scope, session.ShellBody{
		Phase: ledgershell.End, ShellID: id, Status: end.Status, ExitCode: end.ExitCode, Tail: end.Tail, Summary: end.Summary,
	})
	return []modelledger.Row{row}, err
}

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
	if !ledgershell.StatusEnds(status) {
		status = ledgershell.Finished
	}
	return endShell(st, shell.ID, ledgershell.Ending{Status: status, ExitCode: shell.ExitCode, Summary: shell.Summary})
}

func statusOfExit(
	code *int,
) string {
	switch {
	case code == nil:
		return ""
	case *code == 0:
		return ledgershell.Finished
	}
	return ledgershell.Failed
}

func noteShell(
	st modelledger.State,
	shell canonical.ShellEvent,
) (
	[]modelledger.Row,
	error,
) {
	known, ok := st.ShellOf(shell.ID)
	line := ledgershell.Tail(cmp.Or(shell.Note, shell.Summary))
	idle := !ok || !known.Live()
	if idle || line == "" {
		return nil, nil
	}
	row, err := modelledger.NewRow(modelledger.KindShell, known.TurnID, known.Scope, session.ShellBody{
		Phase: ledgershell.Note, ShellID: shell.ID, Tail: line,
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
		ended, err := endShell(st, id, ledgershell.Ending{Status: ledgershell.Finished})
		if err != nil {
			return nil, err
		}
		rows = append(rows, ended...)
	}
	return rows, nil
}

func ToolShellRows(
	st modelledger.State,
	ev canonical.Event,
	scope string,
	turnID string,
) (
	[]modelledger.Row,
	error,
) {
	tool := ev.Tool
	if id := tool.SpawnsShell; id != "" && tool.Kind == ledgertool.KindExecute {
		if _, seen := st.ShellOf(id); !seen {
			row, err := modelledger.NewRow(modelledger.KindShell, turnID, scope, session.ShellBody{
				Phase: ledgershell.Start, ShellID: id, Kind: shellKind(tool.ShellKind),
				Command: tool.Target, Label: tool.Title, Cwd: tool.Cwd, Ref: tool.ShellRef,
				Persistent: tool.ShellPersistent, TimeoutMS: tool.ShellTimeoutMS,
			})
			return []modelledger.Row{row}, err
		}
	}
	if tool.StopsShell != "" && tool.Kind == ledgertool.KindMeta {
		return endShell(st, tool.StopsShell, ledgershell.Ending{Status: ledgershell.Stopped})
	}
	return endShell(st, tool.ID, ledgershell.Ending{
		Status: callEndStatus(ev), ExitCode: tool.ExitCode, Tail: ledgershell.Tail(tool.Output),
	})
}

func RunOf(
	body *session.ToolCall,
	tool *modeltool.Event,
) {
	if tool.ShellRef != "" {
		body.Cwd, body.Ref = tool.Cwd, tool.ShellRef
	}
}

func shellKind(
	kind string,
) string {
	if kind == ledgershell.KindMonitor {
		return kind
	}
	return ledgershell.KindShell
}

func callEndStatus(
	ev canonical.Event,
) string {
	switch {
	case ev.Tool.Interrupted:
		return ledgershell.Stopped
	case ev.Kind == canonical.HookToolFail, ev.Tool.ExitCode != nil && *ev.Tool.ExitCode != 0:
		return ledgershell.Failed
	}
	return ledgershell.Finished
}

func MapTerminalInput(
	st modelledger.State,
	ev canonical.Event,
	_ ingest.Source,
	_ ingest.Refs,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	tool := ev.Tool
	if tool == nil || ev.Subagent != nil {
		return nil, ingest.Effects{}, nil
	}
	id := tool.ID
	if !st.ToolOpen("", id) {
		var found bool
		if id, found = st.OpenToolOfRef("", tool.ShellRef); !found {
			return nil, ingest.Effects{}, nil
		}
	}
	kind, command := st.ToolAim("", id)
	if _, seen := st.ShellOf(id); seen || kind != ledgertool.KindExecute {
		return nil, ingest.Effects{}, nil
	}
	turnID, _ := st.ToolTurn("", id)
	cwd, ref := st.ToolRun("", id)
	rowValue, err := modelledger.NewRow(modelledger.KindShell, turnID, "", session.ShellBody{
		Phase: ledgershell.Start, ShellID: id, Kind: ledgershell.KindShell,
		Command: command, Cwd: cwd, Ref: cmp.Or(ref, tool.ShellRef),
	})
	return []modelledger.Row{rowValue}, ingest.Effects{}, err
}
