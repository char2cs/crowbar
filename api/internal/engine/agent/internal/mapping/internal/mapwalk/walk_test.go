package mapwalk_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"
)

func arrayDoc() map[string]any {
	return map[string]any{
		"turn": map[string]any{
			"items": []any{
				map[string]any{"type": "reasoning", "text": "thinking"},
				map[string]any{"type": "agentMessage", "text": "OK", "phase": "final_answer"},
			},
		},
		"item": map[string]any{
			"content": []any{
				map[string]any{"type": "text", "text": "Reply with exactly: OK"},
			},
		},
		"empty": map[string]any{"items": []any{}},
	}
}

func changesDoc() (doc map[string]any) {
	_ = json.Unmarshal([]byte(`{"item":{"changes":[
	  {"path":"/w/main.go","kind":{"type":"update"},"diff":"@@ -1 +1 @@"},
	  {"path":"/w/util.go","kind":{"type":"add"}}
	]}}`), &doc)
	return doc
}

func collabDoc() map[string]any {
	return map[string]any{
		"item": map[string]any{
			"type":              "collabAgentToolCall",
			"receiverThreadIds": []any{"thread-child-1"},
			"agentsStates": map[string]any{
				"thread-child-1": map[string]any{"status": "completed", "message": "done"},
				"thread-other":   map[string]any{"status": "failed", "message": "boom"},
			},
		},
	}
}

func TestString_WholeKeyWinsOverSegmentWalk(t *testing.T) {
	d := map[string]any{
		"a.b": "whole",
		"a":   map[string]any{"b": "walked"},
	}
	if got := mapfield.String(d, p("a.b")); got != "whole" {
		t.Fatalf("got %q, want the whole-key match", got)
	}
}

func TestString_ABracketedKeyIsStillAddressable(t *testing.T) {
	d := map[string]any{"weird[key]": "kept"}
	if got := mapfield.String(d, p("weird[key]")); got != "kept" {
		t.Fatalf("got %q, want kept (whole-key match wins)", got)
	}
}

func TestString_SelectsFromAnArrayByField(t *testing.T) {
	for path, want := range map[string]string{
		"turn.items[type=agentMessage].text":    "OK",
		"turn.items[type=reasoning].text":       "thinking",
		"turn.items[type=nothingLikeThis].text": "",
		"empty.items[type=x].y":                 "",
	} {
		if got := mapfield.String(arrayDoc(), p(path)); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}

func TestString_ArraySelectionComposesWithAlternation(t *testing.T) {
	got := mapfield.String(arrayDoc(), p("turn.items[type=missing].text", "item.content[type=text].text"))
	if got != "Reply with exactly: OK" {
		t.Fatalf("got %q", got)
	}
}

func TestString_ASelectorSegmentWithNoEqualsOverAnArrayIsEmpty(t *testing.T) {
	d := map[string]any{"arr": []any{map[string]any{"a": "1"}}}
	if got := mapfield.String(d, p("arr[novalue]")); got != "" {
		t.Fatalf("got %q, want empty: a dynamic-key selector over an array must not resolve", got)
	}
}

func TestString_ASelectorSegmentWithAnEmptyFieldIsAPlainKey(t *testing.T) {
	d := map[string]any{"arr": []any{map[string]any{"a": "1"}}}
	if got := mapfield.String(d, p("arr[=novalue]")); got != "" {
		t.Fatalf("got %q, want empty: a selector needs a non-empty field name", got)
	}
}

func TestString_ArraySelectionOnANonArrayIsEmpty(t *testing.T) {
	d := map[string]any{"obj": "not a list"}
	if got := mapfield.String(d, p("obj[type=foo]")); got != "" {
		t.Fatalf("got %q, want empty: a selector over a non-array must not resolve", got)
	}
}

func TestString_ArraySelectionSkipsNonObjectElements(t *testing.T) {
	d := map[string]any{
		"items": []any{"not an object", map[string]any{"type": "foo", "val": "kept"}},
	}
	if got := mapfield.String(d, p("items[type=foo].val")); got != "kept" {
		t.Fatalf("got %q, want kept: the non-object element must be skipped, not matched", got)
	}
}

func TestString_SelectsFromAnArrayByIndex(t *testing.T) {
	if got := mapfield.String(changesDoc(), p("item.changes[0].path")); got != "/w/main.go" {
		t.Fatalf("got %q, want /w/main.go", got)
	}
	if got := mapfield.String(changesDoc(), p("item.changes[1].path")); got != "/w/util.go" {
		t.Fatalf("got %q, want /w/util.go", got)
	}
}

func TestString_IndexSelectionComposesWithAlternation(t *testing.T) {
	got := mapfield.String(changesDoc(), p("item.command", "item.changes[0].path"))
	if got != "/w/main.go" {
		t.Fatalf("got %q, want the fallback branch to resolve", got)
	}
}

func TestString_IndexOutOfRangeIsEmptyNotAPanic(t *testing.T) {
	if got := mapfield.String(changesDoc(), p("item.changes[9].path")); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestString_SelectsANestedFieldOfAnIndexedElement(t *testing.T) {
	if got := mapfield.String(changesDoc(), p("item.changes[0].kind.type")); got != "update" {
		t.Fatalf("got %q, want update", got)
	}
}

func TestString_SelectsAMapValueByADynamicKeyFromASiblingField(t *testing.T) {
	got := mapfield.String(collabDoc(), p("item.agentsStates[receiverThreadIds[0]].status"))
	if got != "completed" {
		t.Fatalf("got %q, want completed", got)
	}
}

func TestString_DynamicKeySelectionReachesANestedField(t *testing.T) {
	got := mapfield.String(collabDoc(), p("item.agentsStates[receiverThreadIds[0]].message"))
	if got != "done" {
		t.Fatalf("got %q, want done", got)
	}
}

func TestString_DynamicKeySelectionThatCannotResolveIsEmpty(t *testing.T) {
	for name, item := range map[string]map[string]any{
		"no entry under the key": {"childId": "gone", "states": map[string]any{"t1": map[string]any{"status": "ok"}}},
		"a non-object target":    {"childId": "x", "states": []any{"not a map"}},
		"an unresolved key path": {"states": map[string]any{"x": "y"}},
	} {
		d := map[string]any{"item": item}
		if got := mapfield.String(d, p("item.states[childId].status")); got != "" {
			t.Errorf("%s: got %q, want empty", name, got)
		}
	}
}

func TestString_DynamicKeySelectorComposesWithAlternation(t *testing.T) {
	got := mapfield.String(collabDoc(), p(
		"item.agentsStates[missing].status", "item.agentsStates[receiverThreadIds[0]].message"))
	if got != "done" {
		t.Fatalf("got %q, want the fallback branch to resolve", got)
	}
}

var _ capability.CapabilitiesChannels = telemetrymap.SurfaceTelemetry(telemetrymap.TelemetryOnSurface)

func p(paths ...string) descriptor.Expr { return descriptor.Paths(paths...) }
