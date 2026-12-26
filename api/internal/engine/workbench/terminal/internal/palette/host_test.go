package palette_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/theme"
)

var errSource = errors.New("source down")

type fakeSource struct {
	row     themerow.Row
	getErr  error
	setErr  error
	written *themerow.Row
}

func (f *fakeSource) Get(
	_ context.Context,
) (
	themerow.Row,
	bool,
	error,
) {
	return f.row, f.row != (themerow.Row{}), f.getErr
}

func (f *fakeSource) Set(
	_ context.Context,
	row themerow.Row,
) error {
	if f.setErr != nil {
		return f.setErr
	}
	f.written = &row
	return nil
}

func TestHost_Theme(t *testing.T) {
	tests := []struct {
		name    string
		source  *fakeSource
		want    palette.Theme
		wantErr error
	}{
		{
			name:   "maps the stored row",
			source: &fakeSource{row: themerow.Row{Background: "#000", Foreground: "#fff"}},
			want:   palette.Theme{Background: "#000", Foreground: "#fff"},
		},
		{name: "no stored theme is empty", source: &fakeSource{}, want: palette.Theme{}},
		{name: "wraps a source failure", source: &fakeSource{getErr: errSource}, wantErr: errSource},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := palette.NewHost(tt.source).Theme(context.Background())

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestHost_SetTheme(t *testing.T) {
	tests := []struct {
		name    string
		source  *fakeSource
		theme   palette.Theme
		want    *themerow.Row
		wantErr error
	}{
		{
			name:   "both colours replace the stored theme",
			source: &fakeSource{row: themerow.Row{Background: "#111", Foreground: "#eee"}},
			theme:  palette.Theme{Background: "#000", Foreground: "#fff"},
			want:   &themerow.Row{Background: "#000", Foreground: "#fff"},
		},
		{
			name:   "an unparseable foreground keeps the stored one",
			source: &fakeSource{row: themerow.Row{Background: "#111", Foreground: "#eee"}},
			theme:  palette.Theme{Background: "#000", Foreground: "nope"},
			want:   &themerow.Row{Background: "#000", Foreground: "#eee"},
		},
		{
			name:   "an unparseable background keeps the stored one",
			source: &fakeSource{row: themerow.Row{Background: "#111", Foreground: "#eee"}},
			theme:  palette.Theme{Background: "", Foreground: "#fff"},
			want:   &themerow.Row{Background: "#111", Foreground: "#fff"},
		},
		{
			name:    "no parseable colour is rejected",
			source:  &fakeSource{},
			theme:   palette.Theme{Background: "x", Foreground: "y"},
			wantErr: palette.ErrUnparseable,
		},
		{
			name:    "a read failure is wrapped",
			source:  &fakeSource{getErr: errSource},
			theme:   palette.Theme{Background: "#000"},
			wantErr: errSource,
		},
		{
			name:    "a write failure is returned",
			source:  &fakeSource{setErr: errSource},
			theme:   palette.Theme{Background: "#000"},
			wantErr: errSource,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := palette.NewHost(tt.source).SetTheme(context.Background(), tt.theme)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, tt.source.written)
		})
	}
}
