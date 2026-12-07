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

func TestThemeViewMapping(t *testing.T) {
	tests := []struct {
		name   string
		stored workbench.Theme
		want   model.TerminalThemeView
	}{
		{
			name:   "both colours",
			stored: workbench.Theme{Background: "#000000", Foreground: "#ffffff"},
			want:   model.TerminalThemeView{Background: "#000000", Foreground: "#ffffff"},
		},
		{
			name:   "unset colours stay empty",
			stored: workbench.Theme{},
			want:   model.TerminalThemeView{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := accessterminal.NewTheme(&fakeHostTheme{theme: tt.stored}).Get(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
