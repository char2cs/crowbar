package shell

import (
	"cmp"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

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
	if id := tool.SpawnsShell; id != "" && tool.Kind == ledger.ToolKindExecute {
		if _, seen := st.ShellOf(id); !seen {
			row, err := modelledger.NewRow(modelledger.KindShell, turnID, scope, session.ShellBody{
				Phase: ledger.ShellStart, ShellID: id, Kind: shellKind(tool.ShellKind),
				Command: tool.Target, Label: tool.Title, Cwd: tool.Cwd, Ref: tool.ShellRef,
				Persistent: tool.ShellPersistent, TimeoutMS: tool.ShellTimeoutMS,
			})
			return []modelledger.Row{row}, err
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
	case ev.Kind == canonical.HookToolFail, ev.Tool.ExitCode != nil && *ev.Tool.ExitCode != 0:
		return ledger.ShellFailed
	}
	return ledger.ShellFinished
}

func MapTerminalInput(
	st modelledger.State,
	ev canonical.Event,
	_ row.Source,
	_ payload.Refs,
) (
	[]modelledger.Row,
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
	rowValue, err := modelledger.NewRow(modelledger.KindShell, turnID, "", session.ShellBody{
		Phase: ledger.ShellStart, ShellID: id, Kind: ledger.ShellKindShell,
		Command: command, Cwd: cwd, Ref: cmp.Or(ref, tool.ShellRef),
	})
	return []modelledger.Row{rowValue}, row.Effects{}, err
}
