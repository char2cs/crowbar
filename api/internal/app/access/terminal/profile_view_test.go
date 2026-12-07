package terminal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	"github.com/char2cs/crowbar/api/internal/app/model"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestProfileViewMapping(t *testing.T) {
	full := workbench.Profile{
		ID:               "p1",
		Name:             "zsh",
		Shell:            "/bin/zsh",
		StartupDirectory: "/work",
		StartupCommands:  []string{"clear"},
		Icon:             "terminal",
		Color:            "#ff0000",
	}
	tests := []struct {
		name   string
		stored []workbench.Profile
		want   []model.TerminalProfileView
	}{
		{
			name:   "every field is copied",
			stored: []workbench.Profile{full},
			want: []model.TerminalProfileView{{
				ID:               "p1",
				Name:             "zsh",
				Shell:            "/bin/zsh",
				StartupDirectory: "/work",
				StartupCommands:  []string{"clear"},
				Icon:             "terminal",
				Color:            "#ff0000",
			}},
		},
		{
			name:   "empty list maps to an empty slice",
			stored: nil,
			want:   []model.TerminalProfileView{},
		},
		{
			name:   "keeps the engine's order",
			stored: []workbench.Profile{{ID: "b", Name: "bash"}, {ID: "a", Name: "zsh"}},
			want:   []model.TerminalProfileView{{ID: "b", Name: "bash"}, {ID: "a", Name: "zsh"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := accessterminal.NewProfiles(fakeProfileReader{profiles: tt.stored}).List(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProfileViewCopiesStartupCommands(t *testing.T) {
	stored := []workbench.Profile{{ID: "p1", StartupCommands: []string{"clear"}}}
	profiles := accessterminal.NewProfiles(fakeProfileReader{profiles: stored})

	got, err := profiles.Profile(context.Background(), "p1")
	require.NoError(t, err)
	stored[0].StartupCommands[0] = "exit"

	assert.Equal(t, []string{"clear"}, got.StartupCommands)
}
