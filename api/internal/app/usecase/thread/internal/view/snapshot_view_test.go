package view_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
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
	busy.Ledger.PendingMove = &ledger.Move{RequestID: "m1", To: "f1"}
	busy.TerminalWait = domainterminal.Wait{Waiting: true, Kind: "choice"}
	live := withLiveRunner(idle, map[string]string{
		"ID": "r1", "ProviderID": "codex", "LaunchModel": "lm", "ReportedEffort": "max",
	})
	tests := []struct {
		name     string
		snapshot agent.ThreadSnapshot
		want     model.ThreadView
	}{
		{"idle", idle, model.ThreadView{ID: "t1", Space: "s1", Version: 3}},
		{
			"busy with a pending move and a terminal wait",
			busy,
			model.ThreadView{
				ID: "t1", Space: "s1", Version: 3, Working: true,
				TerminalWait: &model.ThreadTerminalWaitView{Kind: "choice"},
				PendingMove:  &model.ThreadPendingMoveView{RequestID: "m1", Folder: "f1"},
			},
		},
		{
			"live runner",
			live,
			model.ThreadView{
				ID: "t1", Space: "s1", Version: 3, LiveRunnerID: "r1", ActiveProviderID: "codex",
				LaunchModel: "lm", LaunchEffort: "max",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			usecase := spy.NewUsecase(&spy.Agent{Held: tc.snapshot}, &spy.Files{})

			got, err := usecase.Reads.Snapshot(t.Context(), "t1")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
