package mapping_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestExpr_LiteralIsTheFirstBranchAsWritten(t *testing.T) {
	if got := mapping.Paths("Allow once", "x").Literal(); got != "Allow once" {
		t.Fatalf("Literal = %q", got)
	}
	if got := mapping.Expr(nil).Literal(); got != "" {
		t.Fatalf("Literal of nothing = %q", got)
	}
}

func TestPaths_TrimsEachBranchAndKeepsTheOrder(t *testing.T) {
	paths := mapping.Paths(" first ", "second")
	if got := mapping.String(map[string]any{"first": "a", "second": "b"}, paths); got != "a" {
		t.Fatalf("String = %q, want the first trimmed branch", got)
	}
	if got := mapping.String(map[string]any{"second": "b"}, paths); got != "b" {
		t.Fatalf("String = %q, want the second branch when the first is absent", got)
	}
}
