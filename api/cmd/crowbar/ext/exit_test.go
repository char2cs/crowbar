package ext

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/transport"
)

type exitCase struct {
	name string
	err  error
	want int
}

func TestExitCodeOf(t *testing.T) {
	tests := []exitCase{
		{"a usage error", usage(errors.New("bad flag")), 2},
		{"an unreachable engine", errors.Join(errors.New("ctx"), transport.ErrUnreachable), 19},
		{"a refusal from the engine", errors.New("downgrade refused: 1.0.0 is below installed 2.0.0"), 12},
		{"anything else", errors.New("boom"), 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c exitCase) check(t *testing.T) {
	assert.Equal(t, c.want, ExitCode(c.err))
}
