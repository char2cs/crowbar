package mapexpr_test

import (
	"testing"
)

func TestJoin_JoinsPresentPartsWithSlashAndSkipsTheRest(t *testing.T) {
	key := func(item map[string]any) string {
		return payloadOf(map[string]any{"item": item}).String(exprOf(t, "{join: [item.type, item.tool]}"))
	}
	if got := key(map[string]any{"type": "collabAgentToolCall", "tool": "wait"}); got != "collabAgentToolCall/wait" {
		t.Fatalf("join = %q, want the values joined with /", got)
	}
	if got := key(map[string]any{"type": "commandExecution"}); got != "commandExecution" {
		t.Fatalf("join = %q, want a missing part left out", got)
	}
	if got := key(map[string]any{"tool": "wait"}); got != "wait" {
		t.Fatalf("join = %q, want a missing leading part skipped, leaving the bare remainder", got)
	}
	if payloadOf(map[string]any{}).Present(exprOf(t, "{join: [a, b]}")) {
		t.Fatal("a join of nothing present must be absent")
	}
}
