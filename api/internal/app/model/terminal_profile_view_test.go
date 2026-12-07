package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestTerminalProfileViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source workbench.Profile
		want   model.TerminalProfileView
	}{
		{
			"every field is copied",
			workbench.Profile{
				ID:               "p1",
				Name:             "zsh",
				Shell:            "/bin/zsh",
				StartupDirectory: "/work",
				StartupCommands:  []string{"clear"},
				Icon:             "terminal",
				Color:            "#ff0000",
			},
			model.TerminalProfileView{
				ID:               "p1",
				Name:             "zsh",
				Shell:            "/bin/zsh",
				StartupDirectory: "/work",
				StartupCommands:  []string{"clear"},
				Icon:             "terminal",
				Color:            "#ff0000",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.TerminalProfileViewOf(tc.source))
		})
	}
}

func TestTerminalProfileViewOfCopiesStartupCommands(t *testing.T) {
	source := workbench.Profile{StartupCommands: []string{"clear"}}
	view := model.TerminalProfileViewOf(source)
	source.StartupCommands[0] = "exit"
	assert.Equal(t, []string{"clear"}, view.StartupCommands)
}

func TestTerminalProfileViewsOf(t *testing.T) {
	tests := []struct {
		name    string
		sources []workbench.Profile
		want    []model.TerminalProfileView
	}{
		{"empty", nil, []model.TerminalProfileView{}},
		{
			"keeps the engine's order",
			[]workbench.Profile{{ID: "b", Name: "bash"}, {ID: "a", Name: "zsh"}},
			[]model.TerminalProfileView{{ID: "b", Name: "bash"}, {ID: "a", Name: "zsh"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.TerminalProfileViewsOf(tc.sources))
		})
	}
}
