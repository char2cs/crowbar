package place

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestLive(t *testing.T) {
	tests := map[string]struct {
		rel  string
		want bool
	}{
		"nothing written": {rel: "", want: false},
		"view database":   {rel: "state/" + viewdb.File, want: true},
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
