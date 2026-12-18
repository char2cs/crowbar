package mapvalue_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
)

func TestObjects_ReadsAnArrayOfObjects(t *testing.T) {
	got := mapvalue.Objects(doc(), p("questions"))
	if len(got) != 1 || got[0]["header"] != "Pick" {
		t.Fatalf("got %+v", got)
	}
}

func TestJSON_MarshalsANestedObject(t *testing.T) {
	if got := mapvalue.JSON(doc(), p("item")); len(got) == 0 {
		t.Fatal("want the item object as JSON bytes")
	}
}

func TestObject_ReturnsANestedObjectOrNil(t *testing.T) {
	d := map[string]any{"obj": map[string]any{"a": "1"}, "notobj": "text"}
	if got := mapvalue.Object(d, p("obj")); got == nil || got["a"] != "1" {
		t.Fatalf("Object(obj) = %+v", got)
	}
	if got := mapvalue.Object(d, p("notobj")); got != nil {
		t.Fatalf("Object of a non-object should be nil, got %+v", got)
	}
	if got := mapvalue.Object(d, p("absent")); got != nil {
		t.Fatalf("Object of a missing path should be nil, got %+v", got)
	}
}

func TestJSON_AnEmptyStringLeafIsNilNotEmptyQuotes(t *testing.T) {
	d := map[string]any{"s": ""}
	if got := mapvalue.JSON(d, p("s")); got != nil {
		t.Fatalf("got %q, want nil for an empty string leaf", got)
	}
}

func TestJSON_AnUnmarshalableLeafIsNil(t *testing.T) {
	d := map[string]any{"bad": make(chan int)}
	if got := mapvalue.JSON(d, p("bad")); got != nil {
		t.Fatalf("got %q, want nil for a value json.Marshal cannot encode", got)
	}
}

func TestObjects_ANonArrayLeafIsNilNotAPanic(t *testing.T) {
	d := map[string]any{"notarray": "text"}
	if got := mapvalue.Objects(d, p("notarray")); got != nil {
		t.Fatalf("got %+v, want nil for a non-array leaf", got)
	}
}

func TestListAndStrings_ReadArraysAndTolerateEverythingElse(t *testing.T) {
	d := map[string]any{"mixed": []any{"a", float64(2), "b"}, "scalar": "x"}
	if got := mapvalue.List(d, p("mixed")); len(got) != 3 {
		t.Errorf("List = %v", got)
	}
	texts := mapvalue.Strings(d, p("mixed"))
	wantTexts := len(texts) == 2 && texts[0] == "a" && texts[1] == "b"
	if !wantTexts {
		t.Errorf("Strings = %v", texts)
	}
	for _, path := range []string{"scalar", "absent"} {
		if mapvalue.List(d, p(path)) != nil || mapvalue.Strings(d, p(path)) != nil {
			t.Errorf("%q: a non-array must read as nil", path)
		}
	}
}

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
