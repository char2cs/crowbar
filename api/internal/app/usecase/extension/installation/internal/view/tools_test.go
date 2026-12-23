package view_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation/internal/view"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestToolsKeepNameAndDescription(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		declared []registry.Tool
		want     []extensionview.Tool
	}{
		{name: "none is an empty list", want: []extensionview.Tool{}},
		{
			name:     "schema and access are left out",
			declared: []registry.Tool{{Name: "demo_run", Description: "Runs demo", Schema: "s.json", ReadOnly: true}},
			want:     []extensionview.Tool{{Name: "demo_run", Description: "Runs demo"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, view.Tools(tt.declared))
		})
	}
}
