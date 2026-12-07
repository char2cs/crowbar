package model_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestSelection_Empty(t *testing.T) {
	cases := []struct {
		name      string
		selection model.Selection
		want      bool
	}{
		{name: "no choices made", selection: model.Selection{}, want: true},
		{name: "a model chosen", selection: model.Selection{Model: "m"}, want: false},
		{name: "an effort chosen", selection: model.Selection{Effort: "high"}, want: false},
		{name: "a permission level chosen", selection: model.Selection{PermissionLevel: "ask"}, want: false},
	}
	for _, tc := range cases {
		if got := tc.selection.Empty(); got != tc.want {
			t.Fatalf("%s: Empty() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
