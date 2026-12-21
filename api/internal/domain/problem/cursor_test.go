package problem_test

import (
	"errors"
	"fmt"
	"testing"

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
