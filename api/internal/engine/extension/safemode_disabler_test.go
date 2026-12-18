package extension_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestSafemodeDisabler(t *testing.T) {
	exits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name        string
		exits       string
		wantBlamed  []domain.ExtensionID
		wantCallErr error
	}{
		{"keeps extensions on after a clean history", "", nil, nil},
		{"turns off every installed extension once three exits blame one", exits, []domain.ExtensionID{demoID}, fault.ErrUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.recordExits(t, tt.exits)

			blamed, err := r.ext.Boot(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantBlamed, blamed)
			_, callErr := r.ext.Action(t.Context(), demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
			require.ErrorIs(t, callErr, tt.wantCallErr)
		})
	}
}
