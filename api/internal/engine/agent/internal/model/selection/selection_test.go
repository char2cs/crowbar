package selection_test

import (
	"testing"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

func TestSelection_Empty(t *testing.T) {
	cases := []struct {
		name      string
		selection modelselection.Selection
		want      bool
	}{
		{name: "no choices made", selection: modelselection.Selection{}, want: true},
		{name: "a model chosen", selection: modelselection.Selection{Model: "m"}, want: false},
		{name: "an effort chosen", selection: modelselection.Selection{Effort: "high"}, want: false},
		{name: "a permission level chosen", selection: modelselection.Selection{PermissionLevel: "ask"}, want: false},
	}
	for _, tc := range cases {
		if got := tc.selection.Empty(); got != tc.want {
			t.Fatalf("%s: Empty() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
