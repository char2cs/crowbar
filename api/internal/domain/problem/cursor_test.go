package problem_test

import (
	"errors"
	"fmt"
	"testing"

	asynxmodels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOf_WalksTheChainToTheCodedMessage(t *testing.T) {
	cause := errors.New("disk full")
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"coded message with cause", fmt.Errorf("save: %w", fmt.Errorf("%w: %w", problem.New(problem.Conflict, "busy"), cause)), "busy: disk full"},
		{"coded without message or cause", fmt.Errorf("save: %w", &problem.Error{Code: problem.Conflict}), "internal error"},
		{"coded with cause only", fmt.Errorf("save: %w", &problem.Error{Code: problem.Conflict, Err: cause}), "save: disk full"},
		{"plain chain", fmt.Errorf("save: %w", cause), "save: disk full"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, problem.Of(tc.err).Message)
		})
	}
}

type detailed struct{ detail string }

func (d detailed) Error() string {
	return "exit status 1"
}

func (d detailed) Detail() string {
	return d.detail
}

func TestOf_PrefersAToolsDetail(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"detail replaces the status", fmt.Errorf("run: %w", detailed{detail: " fatal: gone "}), "fatal: gone"},
		{"blank detail keeps the text", fmt.Errorf("run: %w", detailed{}), "run: exit status 1"},
		{"joined parts speak in turn", fmt.Errorf("%w: %w", errors.New("a"), errors.New("b")), "a: b"},
		{"blank error is internal", errors.New(" "), "internal error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, problem.Of(tc.err).Message)
		})
	}
}

func TestOf_SaysNothingOfThePipelineARefusalPassedThrough(t *testing.T) {
	refusal := problem.New(problem.TreeSubtreeWorking, "Stop the chat first")
	wrapped := fmt.Errorf("folder: move: %w", refusal)
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"a refusal inside a failed pipeline", fmt.Errorf("%w: %w", asynxmodels.ErrPipelineFailed, wrapped), "Stop the chat first"},
		{"a refusal that failed validation", fmt.Errorf("send: %w", fmt.Errorf("%w: %w", asynxmodels.ErrValidation, wrapped)), "Stop the chat first"},
		{"a refusal that holds the failure", &problem.Error{Code: problem.Conflict, Message: "Stop the chat first", Err: asynxmodels.ErrPipelineFailed}, "Stop the chat first"},
		{"a tool's words", fmt.Errorf("%w: %w", asynxmodels.ErrPipelineFailed, detailed{detail: "fatal: gone"}), "fatal: gone"},
		{"two writers at once", fmt.Errorf("%w: version conflict (x, v3)", asynxmodels.ErrPipelineFailed), "That did not go through. Try again."},
		{"a refusal kept only as text", fmt.Errorf("%w: %s", asynxmodels.ErrValidation, "folder: move: no"), "That is not possible here."},
		{"nothing there", fmt.Errorf("thread t1: %w", asynxmodels.ErrNotFound), "That is no longer there."},
		{"a full queue", asynxmodels.ErrQueueFull, "Crowbar is busy. Try again."},
		{"a shutdown", fmt.Errorf("send: %w", asynxmodels.ErrShuttingDown), "Crowbar is shutting down."},
		{"a parked delivery", asynxmodels.ErrDeliveryParked, "Crowbar is still catching up. Try again."},
		{"a second delete", asynxmodels.ErrForgetInProgress, "That is already being deleted."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, problem.Of(tc.err).Message)
		})
	}
}

func TestOf_KeepsTheCodeOfAFailureItPutsInItsOwnWords(t *testing.T) {
	err := fmt.Errorf("%w: %w", asynxmodels.ErrPipelineFailed, errors.New("sql: database is locked"))

	got := problem.Of(err)

	assert.Equal(t, problem.Problem{Code: problem.Conflict, Message: "That did not go through. Try again."}, got)
}
