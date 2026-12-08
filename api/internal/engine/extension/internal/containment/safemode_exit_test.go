package containment_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

func TestSafemodeExitSurvivesTheLogFormat(t *testing.T) {
	at := time.Date(2026, 12, 8, 10, 30, 0, 123, time.UTC)
	tests := []struct {
		name string
		exit containment.SafemodeExit
	}{
		{name: "blamed ids", exit: containment.SafemodeExit{At: at, Blamed: []domain.ExtensionID{git, other}}},
		{name: "nobody blamed", exit: containment.SafemodeExit{At: at}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := containment.NewSafemodeExitLog(openRoot(t))
			require.NoError(t, log.Append(tt.exit))
			got, err := log.Recent(at)
			require.NoError(t, err)
			require.Equal(t, []containment.SafemodeExit{tt.exit}, got)
		})
	}
}

func TestSafemodeExitLogSkipsMalformedLines(t *testing.T) {
	root := openRoot(t)
	at := time.Unix(1_000, 0).UTC()
	content := "\nnot-a-time git\n" + at.Format(time.RFC3339Nano) + " git\n"
	require.NoError(t, root.WriteFile(containment.ExitsFile, []byte(content), 0o600))

	got, err := containment.NewSafemodeExitLog(root).Recent(at)

	require.NoError(t, err)
	require.Equal(t, []containment.SafemodeExit{{At: at, Blamed: []domain.ExtensionID{git}}}, got)
}
