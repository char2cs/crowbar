package mapping_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestJoin_JoinsPresentPartsWithSlashAndSkipsTheRest(t *testing.T) {
	key := func(item map[string]any) string {
		return mapping.String(map[string]any{"item": item}, descriptor.Expr{descriptor.Join("item.type", "item.tool")})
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
	if mapping.Present(map[string]any{}, descriptor.Expr{descriptor.Join("a", "b")}) {
		t.Fatal("a join of nothing present must be absent")
	}
}
