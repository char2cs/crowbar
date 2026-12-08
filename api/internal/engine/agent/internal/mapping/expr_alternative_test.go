package mapping_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestPath_ReadsTheTrimmedDottedPath(t *testing.T) {
	doc := map[string]any{"turn": map[string]any{"text": "hello"}}
	if got := mapping.String(doc, descriptor.Expr{descriptor.Path("  turn.text ")}); got != "hello" {
		t.Fatalf("got %q, want hello", got)
	}
}
