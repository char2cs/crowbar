package location

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/home"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestLive(t *testing.T) {
	tests := map[string]struct {
		rel  string
		want bool
	}{
		"nothing written": {rel: "", want: false},
		"view database":   {rel: "state/" + ViewFile, want: true},
		"space file":      {rel: "state/store/" + SpaceFile, want: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			writeRows(t, h, tt.rel)

			got, err := Live(h)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPresent(t *testing.T) {
	tests := map[string]struct {
		rel  string
		want bool
	}{
		"absent":  {rel: "", want: false},
		"present": {rel: "state/" + ViewFile, want: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			writeRows(t, h, tt.rel)

			got, err := Present(h)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func writeRows(
	t *testing.T,
	h home.Home,
	rel string,
) {
	t.Helper()
	if rel == "" {
		return
	}
	testutil.WriteFile(t, h, rel, "rows")
}
