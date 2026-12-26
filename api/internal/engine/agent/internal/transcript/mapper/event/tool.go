package event

import (
	"cmp"
	"strings"

	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/char2cs/crowbar/api/internal/domain/tool"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/tooldiff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/turn"
)

const (
	inlineOutputLines = 5
	inlineOutputBytes = 400
)

func toolPhase(
	kind string,
) string {
	switch kind {
	case canonical.HookToolPost:
		return session.ToolPost
	case canonical.HookToolFail:
		return ledgertool.Fail
	}
	return ledgertool.Pre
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
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	scope string,
	refs ingest.Refs,
) (
	[]modelledger.Row,
	error,
) {
	toolEvent := ev.Tool
	if toolEvent == nil {
		return nil, nil
	}
	phase := toolPhase(ev.Kind)
	id := toolID(st, toolEvent, scope, phase)
	if st.HasToolPhase(scope, id, phase) {
		return nil, nil
	}
	turnID, _ := ingest.TurnFor(st, src, scope, ev.TurnID)
	body := toolBody(st, ev, scope, id, phase, refs)
	row, err := modelledger.NewRow(modelledger.KindToolCall, turnID, scope, body)
	if err != nil {
		return nil, err
	}
	spawned, err := turn.SpawnRows(st, body, turnID)
	rows := append([]modelledger.Row{row}, spawned...)
	if err != nil || phase == ledgertool.Pre {
		return rows, err
	}
	return toolEnded(st, ev, scope, turnID, id, rows)
}

func toolID(
	st modelledger.State,
	toolEvent *modeltool.Event,
	scope string,
	phase string,
) string {
	id := toolEvent.ID
	if id == "" && phase != ledgertool.Pre {
		id, _, _ = st.OpenTool(scope, toolEvent.Name, "")
	}
	if id == "" {
		return "tool-" + uuid.NewString()
	}
	return id
}

func toolBody(
	st modelledger.State,
	ev canonical.Event,
	scope string,
	id string,
	phase string,
	refs ingest.Refs,
) (
	body session.ToolCall,
) {
	toolEvent := ev.Tool
	body = session.ToolCall{
		ToolID: id, Phase: phase, Name: toolEvent.Name, Kind: toolEvent.Kind, Title: toolEvent.Title, Target: tooldiff.ToolTarget(toolEvent),
		Locations: toolLocations(toolEvent), InputRef: refs.Input, ResultRef: refs.Result,
		Error: payload.Caption(toolEvent.Error), DurationMS: toolEvent.DurationMS, ExitCode: toolEvent.ExitCode, Interrupted: toolEvent.Interrupted,
	}
	turn.RunOf(&body, toolEvent)
	turn.ScopeOf(&body, toolEvent)
	if !st.HasToolInput(scope, id) {
		body.InputKey = ledgertool.InputKey(toolEvent.Input)
	}
	if toolEvent.Kind == ledgertool.KindMCP {
		body.MCPServer, body.MCPTool = toolEvent.MCPServer, toolEvent.MCPTool
	}
	if phase == ledgertool.Pre {
		body.Diff = tooldiff.ToolStartDiff(toolEvent)
		return body
	}
	body.Diff, body.Status, body.Output = tooldiff.ToolResultDiff(toolEvent), toolStatus(ev), shortOutput(toolEvent.Output)
	return body
}

func toolEnded(
	st modelledger.State,
	ev canonical.Event,
	scope string,
	turnID string,
	id string,
	rows []modelledger.Row,
) (
	[]modelledger.Row,
	error,
) {
	shells, err := turn.ToolShellRows(st, ev, scope, turnID)
	if err != nil {
		return nil, err
	}
	rows = append(rows, shells...)
	for _, askID := range st.AsksOfTool(scope, id) {
		resolved, err := prompt.ResolveAsk(st, askID, prompt.ResolutionProceeded, nil)
		if err != nil {
			return nil, err
		}
		rows = append(rows, resolved...)
	}
	return rows, nil
}

func toolLocations(
	toolEvent *modeltool.Event,
) (
	out []ledgertool.Location,
) {
	if len(toolEvent.Locations) == 0 {
		return nil
	}
	out = make([]ledgertool.Location, 0, len(toolEvent.Locations))
	for _, location := range toolEvent.Locations {
		out = append(out, ledgertool.Location{Path: tooldiff.SessionPath(location.Path, toolEvent.Cwd), Line: location.Line})
	}
	return out
}

func toolStatus(
	ev canonical.Event,
) string {
	if ev.Kind != canonical.HookToolFail {
		return cmp.Or(ev.Tool.Status, tool.StatusOK)
	}
	if ev.Tool.Status == tool.StatusDeclined {
		return tool.StatusDeclined
	}
	return tool.StatusError
}
