package mapwalk_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapwalk"
)

func TestSelect_ExpandsArraysAndDescendsObjects(t *testing.T) {
	doc := map[string]any{
		"items": []any{
			map[string]any{"name": "a", "tags": []any{"x", "y"}},
			map[string]any{"name": "b", "tags": []any{"z"}},
		},
	}
	cases := []struct {
		name string
		path string
		want []any
	}{
		{name: "a field of each expanded element", path: "items[].name", want: []any{"a", "b"}},
		{name: "an array expanded into its members", path: "items[].tags[]", want: []any{"x", "y", "z"}},
		{name: "a missing key yields nothing", path: "items.absent", want: []any{}},
		{name: "an empty segment yields nothing", path: "items..name", want: nil},
	}
	for _, tc := range cases {
		got := mapwalk.Select([]any{doc}, tc.path)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: Select(%q) = %v, want %v", tc.name, tc.path, got, tc.want)
		}
	}
}

func TestField_WalksADottedPathAndIsNilWhenAbsent(t *testing.T) {
	row := map[string]any{"a": map[string]any{"b": "found"}}
	cases := []struct {
		name string
		path string
		want any
	}{
		{name: "a nested leaf", path: "a.b", want: "found"},
		{name: "a missing leaf", path: "a.c", want: nil},
		{name: "a path through a non-object", path: "a.b.c", want: nil},
	}
	for _, tc := range cases {
		if got := mapwalk.Field(row, tc.path); got != tc.want {
			t.Errorf("%s: Field(%q) = %v, want %v", tc.name, tc.path, got, tc.want)
		}
	}
}
