package flow_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/flow"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestFrom(t *testing.T) {
	tests := []struct {
		name     string
		declared manifest.Flow
		want     flow.Declaration
	}{
		{
			name:     "every key",
			declared: manifest.Flow{ID: "f", Question: "Q", Badge: &manifest.FlowBadge{Icon: "star", Label: "New"}, Instructions: "flows/f.md", Submit: "a.go"},
			want:     flow.Declaration{ID: "f", Question: "Q", Badge: &flow.Badge{Icon: "star", Label: "New"}, Instructions: "flows/f.md", Submit: "a.go"},
		},
		{
			name:     "neither badge nor submit",
			declared: manifest.Flow{ID: "f", Question: "Q", Instructions: "flows/f.md"},
			want:     flow.Declaration{ID: "f", Question: "Q", Instructions: "flows/f.md"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, flow.From(tt.declared))
		})
	}
}
