package codex

import (
	"context"
	"encoding/json"
)

type approval struct {
	method      string
	itemID      string
	reason      string
	command     string
	suggestions []map[string]any
}

func decide(
	ctx context.Context,
	t *turn,
	request approval,
) (
	declined bool,
	err error,
) {
	answer, err := t.conn.wire.call(ctx, request.method, t.scoped(request.params()))
	if err != nil {
		return false, err
	}
	return refuses(answer), nil
}

func (a approval) params() (params map[string]any) {
	params = map[string]any{"itemId": a.itemID, "reason": nilIfEmpty(a.reason)}
	if a.method != askCommand {
		params["grantRoot"] = nil
		return params
	}
	decisions := []any{decisionAccept}
	for _, suggestion := range a.suggestions {
		decisions = append(decisions, suggestion)
	}
	params["command"] = nilIfEmpty(a.command)
	params["availableDecisions"] = append(decisions, decisionCancel)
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
	return decision == decisionDecline || decision == decisionCancel || verdict.Decision == nil
}
