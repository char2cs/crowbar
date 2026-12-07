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

type fakeHostTheme struct {
	theme workbench.Theme
	err   error
}

func (h *fakeHostTheme) HostTheme(
	_ context.Context,
) (
	workbench.Theme,
	error,
) {
	return h.theme, h.err
}

func (h *fakeHostTheme) SetHostTheme(
	_ context.Context,
	theme workbench.Theme,
) error {
	if h.err != nil {
		return h.err
	}
	h.theme = theme
	return nil
}

func TestTheme(t *testing.T) {
	tests := []struct {
		name    string
		engine  *fakeHostTheme
		set     workbench.Theme
		want    model.TerminalThemeView
		wantErr error
	}{
		{
			name:   "set is read back",
			engine: &fakeHostTheme{},
			set:    workbench.Theme{Background: "#000000", Foreground: "#ffffff"},
			want:   model.TerminalThemeView{Background: "#000000", Foreground: "#ffffff"},
		},
		{
			name:    "unparseable theme is refused",
			engine:  &fakeHostTheme{err: workbench.ErrThemeUnparseable},
			set:     workbench.Theme{Background: "nope"},
			wantErr: workbench.ErrThemeUnparseable,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			theme := accessterminal.NewTheme(tt.engine)

			setErr := theme.Set(context.Background(), tt.set)
			got, getErr := theme.Get(context.Background())

			require.ErrorIs(t, setErr, tt.wantErr)
			require.ErrorIs(t, getErr, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}
