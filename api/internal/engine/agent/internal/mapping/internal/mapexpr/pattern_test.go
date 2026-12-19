package mapexpr_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func patternExpr(
	from string,
	pattern string,
) string {
	return "{from: " + from + ", pattern: '" + pattern + "'}"
}

const mcpName = `^mcp__.+?__(?P<v>.+)$`

func TestPattern_KeepsGroupVAndFallsThroughWhenItDoesNotMatch(t *testing.T) {
	paths := exprOf(t, "{first_present: ["+patternExpr("name", mcpName)+", other]}")

	if got := mapfield.String(map[string]any{"name": "mcp__echo__shout", "other": "kept"}, paths); got != "shout" {
		t.Fatalf("got %q, want the group", got)
	}
	if got := mapfield.String(map[string]any{"name": "Bash", "other": "kept"}, paths); got != "kept" {
		t.Fatalf("got %q, want the next branch: a pattern that does not match is absent", got)
	}
	if mapfield.Present(map[string]any{"name": 7}, exprOf(t, patternExpr("name", mcpName))) {
		t.Fatal("a value that is no string must be absent")
	}
}

func TestPattern_RejectsABadRegexpAndAMissingGroupV(t *testing.T) {
	for name, pattern := range map[string]string{"syntax": `^mcp__(?P<v>.+`, "no group v": `^mcp__(.+)$`} {
		if _, err := decodeExpr(patternExpr("name", pattern)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestPattern_ReadsWithoutCompiling(t *testing.T) {
	paths := exprOf(t, patternExpr("name", mcpName))
	doc := map[string]any{"name": "Bash"}

	allocs := testing.AllocsPerRun(100, func() { mapfield.String(doc, paths) })

	if allocs > 20 {
		t.Fatalf("a pattern read made %.0f allocations; the regexp must be compiled once, at build", allocs)
	}
}

func BenchmarkString_PatternBranch(b *testing.B) {
	paths, err := decodeExpr(patternExpr("tool_name", mcpName))
	if err != nil {
		b.Fatal(err)
	}
	b.Run("match", patternRead(paths, "mcp__echo__shout"))
	b.Run("miss", patternRead(paths, "Bash"))
}

func patternRead(
	paths descriptor.Expr,
	tool string,
) func(*testing.B) {
	doc := map[string]any{"tool_name": tool}
	return func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			_ = mapfield.String(doc, paths)
		}
	}
}

var _ capability.CapabilitiesChannels = telemetrymap.SurfaceTelemetry(telemetrymap.TelemetryOnSurface)
