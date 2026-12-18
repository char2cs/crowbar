package mapexpr_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestPath_ReadsTheTrimmedDottedPath(t *testing.T) {
	doc := map[string]any{"turn": map[string]any{"text": "hello"}}
	if got := mapfield.String(doc, descriptor.Paths("  turn.text ")); got != "hello" {
		t.Fatalf("got %q, want hello", got)
	}
}
