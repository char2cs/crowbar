package model_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestSuggestionOptionID_RoundTripsThroughSuggestionIndex(t *testing.T) {
	for _, i := range []int{0, 1, 12} {
		id := model.SuggestionOptionID(i)
		got, ok := model.SuggestionIndex(id)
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
		if _, ok := model.SuggestionIndex(tc.id); ok {
			t.Fatalf("%s: SuggestionIndex(%q) accepted the id", tc.name, tc.id)
		}
	}
}
