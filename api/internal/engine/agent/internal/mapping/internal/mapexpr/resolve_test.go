package mapexpr_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapexpr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func doc() map[string]any {
	return map[string]any{
		"session_id": "s-1",
		"tool_input": map[string]any{
			"command":   "ls -la",
			"file_path": "",
		},
		"turn":  map[string]any{"lastAgentMessage": "done"},
		"item":  map[string]any{"type": "commandExecution", "id": "i-1"},
		"usage": map[string]any{"inputTokens": float64(1200)},
		"questions": []any{
			map[string]any{"header": "Pick", "multiSelect": true},
		},
		"done": true,
	}
}

func p(paths ...string) descriptor.Expr { return descriptor.Paths(paths...) }

func TestString_WalksADottedPath(t *testing.T) {
	if got := payloadOf(doc()).String(p("turn.lastAgentMessage")); got != "done" {
		t.Fatalf("got %q, want done", got)
	}
}

func TestString_AlternationTakesTheFirstNonEmpty(t *testing.T) {
	got := payloadOf(doc()).String(p("tool_input.file_path", "tool_input.command"))
	if got != "ls -la" {
		t.Fatalf("got %q, want the first NON-EMPTY branch", got)
	}
}

func TestString_AlternationSkipsMissingAsWellAsEmpty(t *testing.T) {
	if got := payloadOf(doc()).String(p("nope.nothing", "tool_input.command")); got != "ls -la" {
		t.Fatalf("got %q, want ls -la", got)
	}
}

func TestString_MissingPathIsEmptyNotAPanic(t *testing.T) {
	if got := payloadOf(doc()).String(p("a.b.c.d")); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestString_NoBranchesIsEmpty(t *testing.T) {
	if got := payloadOf(doc()).String(nil); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestString_CommaIsNotAnOperator(t *testing.T) {
	d := map[string]any{"a,b": "kept"}
	if got := payloadOf(d).String(p("a,b")); got != "kept" {
		t.Fatalf("got %q, want kept", got)
	}
}

func TestBool_ReadsABooleanLeaf(t *testing.T) {
	got, ok := payloadOf(doc()).Bool(p("done"))
	if !ok || !got {
		t.Fatalf("got (%v,%v), want (true,true)", got, ok)
	}
}

func TestPresent_SeparatesNullAndOrdinaryValuesFromAnAbsentKey(t *testing.T) {
	if !payloadOf(map[string]any{"transcript_path": nil}).Present(p("transcript_path")) {
		t.Fatal("a JSON null is a present key, not an absent one")
	}
	if payloadOf(map[string]any{}).Present(p("transcript_path")) {
		t.Fatal("a key the payload never carries must not read as present")
	}
	if !payloadOf(doc()).Present(p("session_id")) {
		t.Fatal("a non-empty value must read as present")
	}
}

func TestIsNull_SeparatesAnExplicitNullFromAMissingKeyAndAValue(t *testing.T) {
	d := map[string]any{"nil": nil, "empty": "", "x": "v"}
	for path, want := range map[string]bool{"nil": true, "empty": false, "x": false, "absent": false} {
		if got := payloadOf(d).IsNull(p(path)); got != want {
			t.Errorf("IsNull(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestIsEmpty_OnlyNilAndEmptyStringCountAsEmpty(t *testing.T) {
	d := map[string]any{"f": false, "zero": float64(0), "blank": "", "nil": nil}
	if got, ok := payloadOf(d).Bool(p("f", "nil")); !ok || got {
		t.Fatalf("Bool(f,nil) = (%v,%v), want (false,true): false is an answer", got, ok)
	}
	if got, ok := payloadOf(d).Float(p("zero")); !ok || got != 0 {
		t.Fatalf("Float(zero) = (%v,%v), want (0,true): zero is an answer", got, ok)
	}
	if got := payloadOf(d).String(p("blank", "nil")); got != "" {
		t.Fatalf("all-empty alternation should be empty, got %q", got)
	}
}

func TestPaths_TrimsEachBranchAndKeepsTheOrder(t *testing.T) {
	paths := descriptor.Paths(" first ", "second")
	if got := payloadOf(map[string]any{"first": "a", "second": "b"}).String(paths); got != "a" {
		t.Fatalf("String = %q, want the first trimmed branch", got)
	}
	if got := payloadOf(map[string]any{"second": "b"}).String(paths); got != "b" {
		t.Fatalf("String = %q, want the second branch when the first is absent", got)
	}
}

func payloadOf(doc map[string]any) payload.Payload[descriptor.Expr] {
	return payload.Payload[descriptor.Expr]{Decoded: doc, Resolve: mapexpr.Resolve}
}
