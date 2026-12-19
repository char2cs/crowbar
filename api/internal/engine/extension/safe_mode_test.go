package extension_test

import (
	"context"
	"strings"
	"testing"
	"time"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestSafeMode(t *testing.T) {
	blamedExits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name  string
		exits string
		boot  func(*testing.T, *rig)
		want  extension.SafeMode
	}{
		{"inactive before boot", "", skipBoot, extension.SafeMode{}},
		{"inactive after a clean boot", "", bootOnce, extension.SafeMode{}},
		{"active after a blamed boot", blamedExits, bootOnce, extension.SafeMode{Active: true, Blamed: []domainextension.ID{demoID}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.recordExits(t, tt.exits)
			tt.boot(t, r)

			require.Equal(t, tt.want, r.ext.SafeMode())
		})
	}
}

func skipBoot(
	_ *testing.T,
	_ *rig,
) {
}

func bootOnce(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	_, err := r.ext.Boot(context.Background())
	require.NoError(t, err)
}
