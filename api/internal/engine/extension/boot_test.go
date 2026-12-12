package extension_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestBoot(t *testing.T) {
	blamedExits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name  string
		exits string
		want  []domain.ExtensionID
	}{
		{"blames nobody after a clean history", "", nil},
		{"blames the extension three exits have in common", blamedExits, []domain.ExtensionID{demoID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.recordExits(t, tt.exits)

			blamed, err := r.ext.Boot(context.Background())

			require.NoError(t, err)
			require.Equal(t, tt.want, blamed)
		})
	}
}

func TestBoot_GivesLegacyRecordsAnInstallID(t *testing.T) {
	r := newRig(t)
	r.install(t)
	legacy := r.held(t)
	legacy.InstallID = ""
	r.records.items[demoID] = *legacy

	_, err := r.ext.Boot(context.Background())

	require.NoError(t, err)
	require.NotEmpty(t, r.held(t).InstallID)
}
