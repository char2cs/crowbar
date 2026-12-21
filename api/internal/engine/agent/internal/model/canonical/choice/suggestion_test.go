package choice

import (
	"testing"
)

func TestSuggestionOptionID_RoundTripsThroughSuggestionIndex(t *testing.T) {
	for _, i := range []int{0, 1, 12} {
		id := SuggestionOptionID(i)
		got, ok := SuggestionIndex(id)
		if !ok || got != i {
			t.Fatalf("SuggestionIndex(%q) = (%d, %v), want (%d, true)", id, got, ok, i)
		}
	}
}

func TestSuggestionIndex_RejectsOtherOptionIDs(t *testing.T) {
	cases := []struct {
		name string
		id   string
	}{
		{name: "a non-suggestion option", id: "allow"},
		{name: "a suggestion with no index", id: "suggestion-"},
		{name: "a suggestion with a non-numeric index", id: "suggestion-x"},
		{name: "a suggestion with a negative index", id: "suggestion--1"},
	}
	for _, tc := range cases {
		if _, ok := SuggestionIndex(tc.id); ok {
			t.Fatalf("%s: SuggestionIndex(%q) accepted the id", tc.name, tc.id)
		}
	}
}
