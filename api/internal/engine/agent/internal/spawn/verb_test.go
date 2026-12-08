package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestKnownVerb(t *testing.T) {
	tests := []struct {
		verb string
		want bool
	}{
		{verb: "set_env", want: true},
		{verb: "write_file", want: true},
		{verb: "pass_arg", want: true},
		{verb: "telepathy", want: false},
		{verb: "", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.verb, func(t *testing.T) {
			assert.Equal(t, tc.want, spawn.KnownVerb(tc.verb))
		})
	}
}
