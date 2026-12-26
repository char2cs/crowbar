package turn

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"
)

type Approval struct {
	Method      string
	ItemID      string
	Reason      string
	Command     string
	Suggestions []map[string]any
}

func Decide(
	ctx context.Context,
	t *Turn,
	request Approval,
) (
	declined bool,
	err error,
) {
	answer, err := t.Env.Wire.Call(ctx, request.Method, t.Scoped(request.params()))
	if err != nil {
		return false, err
	}
	return refuses(answer), nil
}

func (a Approval) params() (params map[string]any) {
	params = map[string]any{"itemId": a.ItemID, "reason": NilIfEmpty(a.Reason)}
	if a.Method != wire.AskCommand {
		params["grantRoot"] = nil
		return params
	}
	decisions := []any{wire.DecisionAccept}
	for _, suggestion := range a.Suggestions {
		decisions = append(decisions, suggestion)
	}
	params["command"] = NilIfEmpty(a.Command)
	params["availableDecisions"] = append(decisions, wire.DecisionCancel)
	return params
}

func refuses(
	answer json.RawMessage,
) bool {
	var verdict struct {
		Decision any `json:"decision"`
	}
	if err := json.Unmarshal(answer, &verdict); err != nil {
		return true
	}
	decision, _ := verdict.Decision.(string)
	return decision == wire.DecisionDecline || decision == wire.DecisionCancel || verdict.Decision == nil
}
