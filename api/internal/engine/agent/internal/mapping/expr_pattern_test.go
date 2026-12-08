package mapping_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func mustPattern(
	t *testing.T,
	from string,
	pattern string,
) descriptor.ExprAlternative {
	t.Helper()
	branch, err := descriptor.Pattern(from, pattern)
	if err != nil {
		t.Fatal(err)
	}
	return branch
}

const mcpName = `^mcp__.+?__(?P<v>.+)$`

func TestPattern_KeepsGroupVAndFallsThroughWhenItDoesNotMatch(t *testing.T) {
	paths := descriptor.Expr{mustPattern(t, "name", mcpName), descriptor.Path("other")}

	if got := mapping.String(map[string]any{"name": "mcp__echo__shout", "other": "kept"}, paths); got != "shout" {
		t.Fatalf("got %q, want the group", got)
	}
	if got := mapping.String(map[string]any{"name": "Bash", "other": "kept"}, paths); got != "kept" {
		t.Fatalf("got %q, want the next branch: a pattern that does not match is absent", got)
	}
	if mapping.Present(map[string]any{"name": 7}, descriptor.Expr{mustPattern(t, "name", mcpName)}) {
		t.Fatal("a value that is no string must be absent")
	}
}

func TestPattern_RejectsABadRegexpAndAMissingGroupV(t *testing.T) {
	for name, pattern := range map[string]string{"syntax": `^mcp__(?P<v>.+`, "no group v": `^mcp__(.+)$`} {
		if _, err := descriptor.Pattern("name", pattern); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestPattern_ReadsWithoutCompiling(t *testing.T) {
	paths := descriptor.Expr{mustPattern(t, "name", mcpName)}
	doc := map[string]any{"name": "Bash"}

	allocs := testing.AllocsPerRun(100, func() { mapping.String(doc, paths) })

	if allocs > 20 {
		t.Fatalf("a pattern read made %.0f allocations; the regexp must be compiled once, at build", allocs)
	}
}

func BenchmarkString_PatternBranch(b *testing.B) {
	branch, err := descriptor.Pattern("tool_name", mcpName)
	if err != nil {
		b.Fatal(err)
	}
	paths := descriptor.Expr{branch}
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
			_ = mapping.String(doc, paths)
		}
	}
}
