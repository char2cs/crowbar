package transcript

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

func toolShellRows(
	st ledger.State,
	ev canonical.Event,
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

func runOf(
	body *ledger.ToolCall,
	tool *modeltool.Event,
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
	ev canonical.Event,
) string {
	switch {
	case ev.Tool.Interrupted:
		return ledger.ShellStopped
	case ev.Kind == hook.ToolFail, ev.Tool.ExitCode != nil && *ev.Tool.ExitCode != 0:
		return ledger.ShellFailed
	}
	return ledger.ShellFinished
}

func mapTerminalInput(
	st ledger.State,
	ev canonical.Event,
	_ RowSource,
	_ PayloadRefs,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	tool := ev.Tool
	if tool == nil || ev.Subagent != nil {
		return nil, RowEffects{}, nil
	}
	id := tool.ID
	if !st.ToolOpen("", id) {
		var found bool
		if id, found = st.OpenToolOfRef("", tool.ShellRef); !found {
			return nil, RowEffects{}, nil
		}
	}
	kind, command := st.ToolAim("", id)
	if _, seen := st.ShellOf(id); seen || kind != ledger.ToolKindExecute {
		return nil, RowEffects{}, nil
	}
	turnID, _ := st.ToolTurn("", id)
	cwd, ref := st.ToolRun("", id)
	row, err := ledger.NewRow(ledger.KindShell, turnID, "", ledger.ShellBody{
		Phase: ledger.ShellStart, ShellID: id, Kind: ledger.ShellKindShell,
		Command: command, Cwd: cwd, Ref: cmp.Or(ref, tool.ShellRef),
	})
	return []ledger.Row{row}, RowEffects{}, err
}
