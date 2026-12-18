package view_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestRecordViewMapsTheRecord(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := []struct {
		name   string
		record agent.Thread
		want   model.ThreadView
	}{
		{
			"record fields",
			agent.Thread{
				ID: "t1", SpaceID: "s1", Title: "Fix", CreatedAt: created, ProviderID: "claude",
				Model: "m", Effort: "high", Surface: "chat", PermissionLevel: "ask",
			},
			model.ThreadView{
				ID: "t1", Space: "s1", Title: "Fix", CreatedAt: created, ActiveProviderID: "claude",
				Model: "m", Effort: "high", Surface: "chat",
			},
		},
		{
			"pinned permission level",
			agent.Thread{ID: "t1", SpaceID: "s1", PermissionLevel: "ask", PermissionLevelExplicit: true},
			model.ThreadView{ID: "t1", Space: "s1", PermissionLevel: "ask"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			usecase := spy.NewUsecase(&spy.Agent{Record: tc.record}, &spy.Files{})

			got, err := usecase.Reads.Get(t.Context(), "t1")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
