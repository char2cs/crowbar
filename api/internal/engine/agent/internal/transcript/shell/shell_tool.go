package shell

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

func ToolShellRows(
	st ledger.State,
	ev model.CanonicalEvent,
	scope string,
	turnID string,
) (
	[]ledger.Row,
	error,
) {
	tool := ev.Tool
	if id := tool.SpawnsShell; id != "" && tool.Kind == ledger.ToolKindExecute {
		if _, seen := st.ShellOf(id); !seen {
			row, err := ledger.NewRow(ledger.KindShell, turnID, scope, ledger.ShellBody{
				Phase: ledger.ShellStart, ShellID: id, Kind: shellKind(tool.ShellKind),
				Command: tool.Target, Label: tool.Title, Cwd: tool.Cwd, Ref: tool.ShellRef,
				Persistent: tool.ShellPersistent, TimeoutMS: tool.ShellTimeoutMS,
			})
			return []ledger.Row{row}, err
		}
	}
	if tool.StopsShell != "" && tool.Kind == ledger.ToolKindMeta {
		return endShell(st, tool.StopsShell, ledger.ShellEnding{Status: ledger.ShellStopped})
	}
	return endShell(st, tool.ID, ledger.ShellEnding{
		Status: callEndStatus(ev), ExitCode: tool.ExitCode, Tail: ledger.ShellTail(tool.Output),
	})
}

func RunOf(
	body *ledger.ToolCall,
	tool *model.ToolEvent,
) {
	if tool.ShellRef != "" {
		body.Cwd, body.Ref = tool.Cwd, tool.ShellRef
	}
}

func shellKind(
	kind string,
) string {
	if kind == ledger.ShellKindMonitor {
		return kind
	}
	return ledger.ShellKindShell
}

func callEndStatus(
	ev model.CanonicalEvent,
) string {
	switch {
	case ev.Tool.Interrupted:
		return ledger.ShellStopped
	case ev.Kind == model.HookToolFail, ev.Tool.ExitCode != nil && *ev.Tool.ExitCode != 0:
		return ledger.ShellFailed
	}
	return ledger.ShellFinished
}

func MapTerminalInput(
	st ledger.State,
	ev model.CanonicalEvent,
	_ row.Source,
	_ payload.Refs,
) (
	[]ledger.Row,
	row.Effects,
	error,
) {
	tool := ev.Tool
	if tool == nil || ev.Subagent != nil {
		return nil, row.Effects{}, nil
	}
	id := tool.ID
	if !st.ToolOpen("", id) {
		var found bool
		if id, found = st.OpenToolOfRef("", tool.ShellRef); !found {
			return nil, row.Effects{}, nil
		}
	}
	kind, command := st.ToolAim("", id)
	if _, seen := st.ShellOf(id); seen || kind != ledger.ToolKindExecute {
		return nil, row.Effects{}, nil
	}
	turnID, _ := st.ToolTurn("", id)
	cwd, ref := st.ToolRun("", id)
	rowValue, err := ledger.NewRow(ledger.KindShell, turnID, "", ledger.ShellBody{
		Phase: ledger.ShellStart, ShellID: id, Kind: ledger.ShellKindShell,
		Command: command, Cwd: cwd, Ref: cmp.Or(ref, tool.ShellRef),
	})
	return []ledger.Row{rowValue}, row.Effects{}, err
}
