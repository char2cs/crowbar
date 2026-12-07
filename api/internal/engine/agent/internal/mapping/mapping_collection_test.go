package mapping_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestObjects_ReadsAnArrayOfObjects(t *testing.T) {
	got := mapping.Objects(doc(), p("questions"))
	if len(got) != 1 || got[0]["header"] != "Pick" {
		t.Fatalf("got %+v", got)
	}
}

func TestJSON_MarshalsANestedObject(t *testing.T) {
	if got := mapping.JSON(doc(), p("item")); len(got) == 0 {
		t.Fatal("want the item object as JSON bytes")
	}
}

func TestObject_ReturnsANestedObjectOrNil(t *testing.T) {
	d := map[string]any{"obj": map[string]any{"a": "1"}, "notobj": "text"}
	if got := mapping.Object(d, p("obj")); got == nil || got["a"] != "1" {
		t.Fatalf("Object(obj) = %+v", got)
	}
	if got := mapping.Object(d, p("notobj")); got != nil {
		t.Fatalf("Object of a non-object should be nil, got %+v", got)
	}
	if got := mapping.Object(d, p("absent")); got != nil {
		t.Fatalf("Object of a missing path should be nil, got %+v", got)
	}
}

func TestJSON_AnEmptyStringLeafIsNilNotEmptyQuotes(t *testing.T) {
	d := map[string]any{"s": ""}
	if got := mapping.JSON(d, p("s")); got != nil {
		t.Fatalf("got %q, want nil for an empty string leaf", got)
	}
}

func TestJSON_AnUnmarshalableLeafIsNil(t *testing.T) {
	d := map[string]any{"bad": make(chan int)}
	if got := mapping.JSON(d, p("bad")); got != nil {
		t.Fatalf("got %q, want nil for a value json.Marshal cannot encode", got)
	}
}

func TestObjects_ANonArrayLeafIsNilNotAPanic(t *testing.T) {
	d := map[string]any{"notarray": "text"}
	if got := mapping.Objects(d, p("notarray")); got != nil {
		t.Fatalf("got %+v, want nil for a non-array leaf", got)
	}
}

func TestListAndStrings_ReadArraysAndTolerateEverythingElse(t *testing.T) {
	d := map[string]any{"mixed": []any{"a", float64(2), "b"}, "scalar": "x"}
	if got := mapping.List(d, p("mixed")); len(got) != 3 {
		t.Errorf("List = %v", got)
	}
	texts := mapping.Strings(d, p("mixed"))
	wantTexts := len(texts) == 2 && texts[0] == "a" && texts[1] == "b"
	if !wantTexts {
		t.Errorf("Strings = %v", texts)
	}
	for _, path := range []string{"scalar", "absent"} {
		if mapping.List(d, p(path)) != nil || mapping.Strings(d, p(path)) != nil {
			t.Errorf("%q: a non-array must read as nil", path)
		}
	}
}
