package transcript

import (
	"cmp"
	"strings"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

const (
	inlineOutputLines = 5
	inlineOutputBytes = 400
)

func toolPhase(
	kind string,
) string {
	switch kind {
	case hook.ToolPost:
		return ledger.ToolPost
	case hook.ToolFail:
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

func mapTool(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
	scope string,
	refs PayloadRefs,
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
	turnID, _ := turnFor(st, src, scope, ev.TurnID)
	body := toolBody(st, ev, scope, id, phase, refs)
	row, err := ledger.NewRow(ledger.KindToolCall, turnID, scope, body)
	if err != nil {
		return nil, err
	}
	spawned, err := spawnRows(st, body, turnID)
	rows := append([]ledger.Row{row}, spawned...)
	if err != nil || phase == ledger.ToolPre {
		return rows, err
	}
	return toolEnded(st, ev, scope, turnID, id, rows)
}

func toolID(
	st ledger.State,
	tool *modeltool.Event,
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
	ev canonical.Event,
	scope string,
	id string,
	phase string,
	refs PayloadRefs,
) (
	body ledger.ToolCall,
) {
	tool := ev.Tool
	body = ledger.ToolCall{
		ToolID: id, Phase: phase, Name: tool.Name, Kind: tool.Kind, Title: tool.Title, Target: toolTarget(tool),
		Locations: toolLocations(tool), InputRef: refs.Input, ResultRef: refs.Result,
		Error: caption(tool.Error), DurationMS: tool.DurationMS, ExitCode: tool.ExitCode, Interrupted: tool.Interrupted,
	}
	runOf(&body, tool)
	scopeOf(&body, tool)
	if !st.HasToolInput(scope, id) {
		body.InputKey = ledger.InputKey(tool.Input)
	}
	if tool.Kind == ledger.ToolKindMCP {
		body.MCPServer, body.MCPTool = tool.MCPServer, tool.MCPTool
	}
	if phase == ledger.ToolPre {
		body.Diff = toolStartDiff(tool)
		return body
	}
	body.Diff, body.Status, body.Output = toolResultDiff(tool), toolStatus(ev), shortOutput(tool.Output)
	return body
}

func toolEnded(
	st ledger.State,
	ev canonical.Event,
	scope string,
	turnID string,
	id string,
	rows []ledger.Row,
) (
	[]ledger.Row,
	error,
) {
	shells, err := toolShellRows(st, ev, scope, turnID)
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
	tool *modeltool.Event,
) (
	out []ledger.ToolLocation,
) {
	if len(tool.Locations) == 0 {
		return nil
	}
	out = make([]ledger.ToolLocation, 0, len(tool.Locations))
	for _, location := range tool.Locations {
		out = append(out, ledger.ToolLocation{Path: sessionPath(location.Path, tool.Cwd), Line: location.Line})
	}
	return out
}

func toolStatus(
	ev canonical.Event,
) string {
	if ev.Kind != hook.ToolFail {
		return cmp.Or(ev.Tool.Status, domain.ToolStatusOK)
	}
	if ev.Tool.Status == domain.ToolStatusDeclined {
		return domain.ToolStatusDeclined
	}
	return domain.ToolStatusError
}
