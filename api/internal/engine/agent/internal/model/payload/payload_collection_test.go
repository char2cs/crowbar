package payload_test

import (
	"testing"
)

func TestObjects_ReadsAnArrayOfObjects(t *testing.T) {
	got := payloadOf(doc()).Objects("questions")
	if len(got) != 1 || got[0]["header"] != "Pick" {
		t.Fatalf("got %+v", got)
	}
}

func TestJSON_MarshalsANestedObject(t *testing.T) {
	if got := payloadOf(doc()).JSON("item"); len(got) == 0 {
		t.Fatal("want the item object as JSON bytes")
	}
}

func TestObject_ReturnsANestedObjectOrNil(t *testing.T) {
	d := map[string]any{"obj": map[string]any{"a": "1"}, "notobj": "text"}
	if got := payloadOf(d).Object("obj"); got == nil || got["a"] != "1" {
		t.Fatalf("Object(obj) = %+v", got)
	}
	if got := payloadOf(d).Object("notobj"); got != nil {
		t.Fatalf("Object of a non-object should be nil, got %+v", got)
	}
	if got := payloadOf(d).Object("absent"); got != nil {
		t.Fatalf("Object of a missing path should be nil, got %+v", got)
	}
}

func TestJSON_AnEmptyStringLeafIsNilNotEmptyQuotes(t *testing.T) {
	d := map[string]any{"s": ""}
	if got := payloadOf(d).JSON("s"); got != nil {
		t.Fatalf("got %q, want nil for an empty string leaf", got)
	}
}

func TestJSON_AnUnmarshalableLeafIsNil(t *testing.T) {
	d := map[string]any{"bad": make(chan int)}
	if got := payloadOf(d).JSON("bad"); got != nil {
		t.Fatalf("got %q, want nil for a value json.Marshal cannot encode", got)
	}
}

func TestObjects_ANonArrayLeafIsNilNotAPanic(t *testing.T) {
	d := map[string]any{"notarray": "text"}
	if got := payloadOf(d).Objects("notarray"); got != nil {
		t.Fatalf("got %+v, want nil for a non-array leaf", got)
	}
}

func TestListAndStrings_ReadArraysAndTolerateEverythingElse(t *testing.T) {
	d := map[string]any{"mixed": []any{"a", float64(2), "b"}, "scalar": "x"}
	if got := payloadOf(d).List("mixed"); len(got) != 3 {
		t.Errorf("List = %v", got)
	}
	texts := payloadOf(d).Strings("mixed")
	wantTexts := len(texts) == 2 && texts[0] == "a" && texts[1] == "b"
	if !wantTexts {
		t.Errorf("Strings = %v", texts)
	}
	for _, path := range []string{"scalar", "absent"} {
		if payloadOf(d).List(path) != nil || payloadOf(d).Strings(path) != nil {
			t.Errorf("%q: a non-array must read as nil", path)
		}
	}
}
