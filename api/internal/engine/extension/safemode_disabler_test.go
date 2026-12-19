package extension_test

import (
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestSafemodeDisabler(t *testing.T) {
	exits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name        string
		exits       string
		wantBlamed  []extension.ID
		wantCallErr error
	}{
		{"keeps extensions on after a clean history", "", nil, nil},
		{"turns off every installed extension once three exits blame one", exits, []extension.ID{demoID}, model.ErrUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.recordExits(t, tt.exits)

			blamed, err := r.ext.Boot(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantBlamed, blamed)
			_, callErr := r.ext.Action(t.Context(), demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
			require.ErrorIs(t, callErr, tt.wantCallErr)
		})
	}
}
