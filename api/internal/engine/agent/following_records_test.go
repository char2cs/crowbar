package agent_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestFollowingRecordsGet(t *testing.T) {
	tests := []struct {
		name     string
		explicit string
		want     string
	}{
		{name: "an inherited level follows the current default", want: "full-auto"},
		{name: "an explicit level keeps its pick", explicit: "trusted", want: "trusted"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			stages := agent.StagesOf(w.agent)
			require.NoError(t, stages.Defaults.Set(t.Context(), "guarded"))
			w.create(t, "t1")
			if tt.explicit != "" {
				require.NoError(t, stages.Thread.SetPermissionLevel(t.Context(), "t1", tt.explicit))
			}
			require.NoError(t, stages.Defaults.Set(t.Context(), "full-auto"))

			record, err := stages.Following.Get(t.Context(), "t1")

			require.NoError(t, err)
			require.Equal(t, tt.want, record.PermissionLevel)
		})
	}
}
