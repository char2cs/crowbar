package threadmapper_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/app/model/waitview"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func withLiveRunner(
	snapshot agent.ThreadSnapshot,
	fields map[string]string,
) agent.ThreadSnapshot {
	live := reflect.New(reflect.TypeOf(snapshot.Live).Elem())
	for name, value := range fields {
		live.Elem().FieldByName(name).SetString(value)
	}
	reflect.ValueOf(&snapshot).Elem().FieldByName("Live").Set(live)
	return snapshot
}

func TestSnapshotViewMapsTheFacts(t *testing.T) {
	t.Parallel()

	idle := agent.ThreadSnapshot{Record: agent.Thread{ID: "t1", SpaceID: "s1"}, Version: 3}
	busy := idle
	busy.Ledger.Busy = true
	busy.Ledger.PendingMove = &move.Move{RequestID: "m1", To: "f1"}
	busy.TerminalWait = domainterminal.Wait{Waiting: true, Kind: "choice"}
	live := withLiveRunner(idle, map[string]string{
		"ID": "r1", "ProviderID": "codex", "LaunchModel": "lm", "ReportedEffort": "max",
	})
	tests := []struct {
		name     string
		snapshot agent.ThreadSnapshot
		want     threadview.View
	}{
		{"idle", idle, threadview.View{ID: "t1", Space: "s1", Version: 3}},
		{
			"busy with a pending move and a terminal wait",
			busy,
			threadview.View{
				ID: "t1", Space: "s1", Version: 3, Working: true,
				TerminalWait: &waitview.View{Kind: "choice"},
				PendingMove:  &threadview.PendingMoveView{RequestID: "m1", Folder: "f1"},
			},
		},
		{
			"live runner",
			live,
			threadview.View{
				ID: "t1", Space: "s1", Version: 3, LiveRunnerID: "r1", ActiveProviderID: "codex",
				LaunchModel: "lm", LaunchEffort: "max",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, threadmapper.SnapshotView(tc.snapshot))
		})
	}
}
