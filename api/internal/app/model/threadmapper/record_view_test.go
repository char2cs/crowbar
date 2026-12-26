package threadmapper_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestRecordViewMapsTheRecord(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := []struct {
		name   string
		record agent.Thread
		want   threadview.View
	}{
		{
			"record fields",
			agent.Thread{
				ID: "t1", SpaceID: "s1", Title: "Fix", CreatedAt: created, ProviderID: "claude",
				Model: "m", Effort: "high", Surface: "chat", PermissionLevel: "ask",
			},
			threadview.View{
				ID: "t1", Space: "s1", Title: "Fix", CreatedAt: created, ActiveProviderID: "claude",
				Model: "m", Effort: "high", Surface: "chat",
			},
		},
		{
			"a failed thread carries its reason",
			agent.Thread{ID: "t1", SpaceID: "s1", State: "failed", Reason: "no binary"},
			threadview.View{ID: "t1", Space: "s1", State: "failed", Reason: "no binary"},
		},
		{
			"pinned permission level",
			agent.Thread{ID: "t1", SpaceID: "s1", PermissionLevel: "ask", PermissionLevelExplicit: true},
			threadview.View{ID: "t1", Space: "s1", PermissionLevel: "ask"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, threadmapper.RecordView(tc.record))
		})
	}
}
