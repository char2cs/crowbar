package fact

import (
	"cmp"
	"strings"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/tooldiff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

const (
	inlineOutputLines = 5
	inlineOutputBytes = 400
)

func toolPhase(
	kind string,
) string {
	switch kind {
	case model.HookToolPost:
		return ledger.ToolPost
	case model.HookToolFail:
		return ledger.ToolFail
	}
	return ledger.ToolPre
}

func shortOutput(
	out string,
) string {
	out = strings.TrimRight(out, "\n")
	if len(out) > inlineOutputBytes || strings.Count(out, "\n") >= inlineOutputLines {
		return ""
	}
	return out
}

func MapTool(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	scope string,
	refs payload.Refs,
) (
	[]ledger.Row,
	error,
) {
	tool := ev.Tool
	if tool == nil {
		return nil, nil
	}
	phase := toolPhase(ev.Kind)
	id := toolID(st, tool, scope, phase)
	if st.HasToolPhase(scope, id, phase) {
		return nil, nil
	}
	turnID, _ := turn.For(st, src, scope, ev.TurnID)
	body := toolBody(st, ev, scope, id, phase, refs)
	row, err := ledger.NewRow(ledger.KindToolCall, turnID, scope, body)
	if err != nil {
		return nil, err
	}
	spawned, err := subagent.SpawnRows(st, body, turnID)
	rows := append([]ledger.Row{row}, spawned...)
	if err != nil || phase == ledger.ToolPre {
		return rows, err
	}
	return toolEnded(st, ev, scope, turnID, id, rows)
}

func toolID(
	st ledger.State,
	tool *model.ToolEvent,
	scope string,
	phase string,
) string {
	id := tool.ID
	if id == "" && phase != ledger.ToolPre {
		id, _, _ = st.OpenTool(scope, tool.Name, "")
	}
	if id == "" {
		return "tool-" + uuid.NewString()
	}
	return id
}

func toolBody(
	st ledger.State,
	ev model.CanonicalEvent,
	scope string,
	id string,
	phase string,
	refs payload.Refs,
) (
	body ledger.ToolCall,
) {
	tool := ev.Tool
	body = ledger.ToolCall{
		ToolID: id, Phase: phase, Name: tool.Name, Kind: tool.Kind, Title: tool.Title, Target: tooldiff.ToolTarget(tool),
		Locations: toolLocations(tool), InputRef: refs.Input, ResultRef: refs.Result,
		Error: payload.Caption(tool.Error), DurationMS: tool.DurationMS, ExitCode: tool.ExitCode, Interrupted: tool.Interrupted,
	}
	shell.RunOf(&body, tool)
	subagent.ScopeOf(&body, tool)
	if !st.HasToolInput(scope, id) {
		body.InputKey = ledger.InputKey(tool.Input)
	}
	if tool.Kind == ledger.ToolKindMCP {
		body.MCPServer, body.MCPTool = tool.MCPServer, tool.MCPTool
	}
	if phase == ledger.ToolPre {
		body.Diff = tooldiff.ToolStartDiff(tool)
		return body
	}
	body.Diff, body.Status, body.Output = tooldiff.ToolResultDiff(tool), toolStatus(ev), shortOutput(tool.Output)
	return body
}

func toolEnded(
	st ledger.State,
	ev model.CanonicalEvent,
	scope string,
	turnID string,
	id string,
	rows []ledger.Row,
) (
	[]ledger.Row,
	error,
) {
	shells, err := shell.ToolShellRows(st, ev, scope, turnID)
	if err != nil {
		return nil, err
	}
	rows = append(rows, shells...)
	for _, askID := range st.AsksOfTool(scope, id) {
		resolved, err := ledger.ResolveAsk(st, askID, ledger.ResolutionProceeded, nil)
		if err != nil {
			return nil, err
		}
		rows = append(rows, resolved...)
	}
	return rows, nil
}

func toolLocations(
	tool *model.ToolEvent,
) (
	out []ledger.ToolLocation,
) {
	if len(tool.Locations) == 0 {
		return nil
	}
	out = make([]ledger.ToolLocation, 0, len(tool.Locations))
	for _, location := range tool.Locations {
		out = append(out, ledger.ToolLocation{Path: tooldiff.SessionPath(location.Path, tool.Cwd), Line: location.Line})
	}
	return out
}

func toolStatus(
	ev model.CanonicalEvent,
) string {
	if ev.Kind != model.HookToolFail {
		return cmp.Or(ev.Tool.Status, domain.ToolStatusOK)
	}
	if ev.Tool.Status == domain.ToolStatusDeclined {
		return domain.ToolStatusDeclined
	}
	return domain.ToolStatusError
}
