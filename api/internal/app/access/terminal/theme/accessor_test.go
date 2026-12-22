package theme_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	terminaltheme "github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type fakeHostTheme struct {
	theme terminal.Theme
	err   error
}

func (h *fakeHostTheme) HostTheme(
	_ context.Context,
) (
	terminal.Theme,
	error,
) {
	return h.theme, h.err
}

func (h *fakeHostTheme) SetHostTheme(
	_ context.Context,
	theme terminal.Theme,
) error {
	if h.err != nil {
		return h.err
	}
	h.theme = theme
	return nil
}

func TestTheme_SetMapsToWorkbench(t *testing.T) {
	engine := &fakeHostTheme{}

	err := terminaltheme.New(engine).Set(
		context.Background(),
		terminalview.ThemeView{Background: "#101010", Foreground: "#eeeeee"},
	)

	require.NoError(t, err)
	assert.Equal(t, terminal.Theme{Background: "#101010", Foreground: "#eeeeee"}, engine.theme)
}

func TestTheme(t *testing.T) {
	tests := []struct {
		name    string
		engine  *fakeHostTheme
		set     terminalview.ThemeView
		want    terminalview.ThemeView
		wantErr error
	}{
		{
			name:   "set is read back",
			engine: &fakeHostTheme{},
			set:    terminalview.ThemeView{Background: "#000000", Foreground: "#ffffff"},
			want:   terminalview.ThemeView{Background: "#000000", Foreground: "#ffffff"},
		},
		{
			name:    "unparseable theme is refused",
			engine:  &fakeHostTheme{err: terminal.ErrThemeUnparseable},
			set:     terminalview.ThemeView{Background: "nope"},
			wantErr: terminal.ErrThemeUnparseable,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			theme := terminaltheme.New(tt.engine)

			setErr := theme.Set(context.Background(), tt.set)
			got, getErr := theme.Get(context.Background())

			require.ErrorIs(t, setErr, tt.wantErr)
			require.ErrorIs(t, getErr, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestThemeViewMapping(t *testing.T) {
	tests := []struct {
		name   string
		stored terminal.Theme
		want   terminalview.ThemeView
	}{
		{
			name:   "both colours",
			stored: terminal.Theme{Background: "#000000", Foreground: "#ffffff"},
			want:   terminalview.ThemeView{Background: "#000000", Foreground: "#ffffff"},
		},
		{
			name:   "unset colours stay empty",
			stored: terminal.Theme{},
			want:   terminalview.ThemeView{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := terminaltheme.New(&fakeHostTheme{theme: tt.stored}).Get(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
