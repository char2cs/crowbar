package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestFrom(t *testing.T) {
	tests := []struct {
		name     string
		declared manifest.Command
		want     command.Declaration
	}{
		{"fields", manifest.Command{ID: "a.c", Title: "C", When: []string{"space"}, Keybinding: "ctrl+k"}, command.Declaration{ID: "a.c", Title: "C", When: []string{"space"}, Keybinding: "ctrl+k"}},
		{"opens", manifest.Command{ID: "a.c", Opens: &manifest.Opens{IDETab: "t"}}, command.Declaration{ID: "a.c", Opens: &open.Contribution{IDETab: "t"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, command.From(tt.declared))
		})
	}
}
