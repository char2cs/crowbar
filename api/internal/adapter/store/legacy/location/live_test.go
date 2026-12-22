package location

import (
	"testing"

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
			if tt.rel != "" {
				testutil.WriteFile(t, h, tt.rel, "rows")
			}

			got, err := Live(h)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPresent(t *testing.T) {
	tests := map[string]struct {
		write bool
		want  bool
	}{
		"absent":  {write: false, want: false},
		"present": {write: true, want: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			if tt.write {
				testutil.WriteFile(t, h, "state/"+ViewFile, "rows")
			}

			got, err := Present(h)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
