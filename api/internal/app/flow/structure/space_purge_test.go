package structure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestSpaceRun_StopsWorkingThreadsThenDeletesEveryThread(t *testing.T) {
	w := newSpaceWorld(nil)
	w.records = []agent.Thread{
		threadFixture("parent", "ready"),
		threadFixture("busy", "running"),
		threadFixture("waiting", "pending"),
		threadFixture("child", "running"),
	}

	if err := w.space().Run(context.Background(), w.task()); err != nil {
		t.Fatalf("a working thread must not refuse the delete: %v", err)
	}

	assertLog(t, w.log, []string{
		"stop:busy", "stop:child",
		"delete:parent", "delete:busy", "delete:waiting", "delete:child",
		"forget", "record",
	})
}

func TestSpaceRun_ThreadsDeletedWithTheirParentAreNotAnError(t *testing.T) {
	w := newSpaceWorld(nil)
	w.records = []agent.Thread{threadFixture("parent", "ready"), threadFixture("child", "ready")}
	w.deleteErrs["child"] = notFound()

	if err := w.space().Run(context.Background(), w.task()); err != nil {
		t.Fatalf("err = %v", err)
	}

	assertLog(t, w.log, []string{"delete:parent", "delete:child", "forget", "record"})
}

type spaceThreadFailure struct {
	name    string
	arrange func(w *spaceWorld)
	wantLog []string
}

func runSpaceThreadFailure(
	t *testing.T,
	tt spaceThreadFailure,
) {
	t.Helper()
	w := newSpaceWorld(nil)
	w.records = []agent.Thread{threadFixture("busy", "running")}
	tt.arrange(w)

	err := w.space().Run(context.Background(), w.task())

	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want %v", err, errBoom)
	}
	assertLog(t, w.log, tt.wantLog)
}

func TestSpaceRun_ThreadFailuresStopTheDelete(t *testing.T) {
	tests := []spaceThreadFailure{
		{
			name:    "stop fails",
			arrange: func(w *spaceWorld) { w.stopErr = errBoom },
			wantLog: []string{"stop:busy"},
		},
		{
			name:    "delete fails",
			arrange: func(w *spaceWorld) { w.deleteErrs["busy"] = errBoom },
			wantLog: []string{"stop:busy", "delete:busy"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runSpaceThreadFailure(t, tt) })
	}
}
