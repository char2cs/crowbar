package due_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

type driveCase struct {
	name    string
	ready   bool
	runErr  error
	restErr error
	want    int
	ran     chan string
}

func (c driveCase) isReady(
	ledger.State,
) bool {
	return c.ready
}

func (c driveCase) execute(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	c.ran <- threadID
	return true, c.runErr
}

func (c driveCase) finished(
	context.Context,
	string,
) error {
	return c.restErr
}

func (c driveCase) run(
	t *testing.T,
) {
	c.ran = make(chan string, 1)
	background := presence.NewBackground()

	due.NewDrive(c.isReady, c.execute, c.finished, background).Changed("t1", ledger.State{})

	for range c.want {
		assert.Equal(t, "t1", <-c.ran)
	}
	background.Stop()
	assert.Empty(t, c.ran)
}

func TestDrive_RunsWhatWaitedOnceTheThreadIsReadyAndTheCLIRests(t *testing.T) {
	tests := []driveCase{
		{name: "ready", ready: true, want: 1},
		{name: "a failure is logged and not fatal", ready: true, runErr: errors.New("boom"), want: 1},
		{name: "not ready"},
		{name: "a CLI that never rests", ready: true, restErr: errors.New("shutting down")},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
