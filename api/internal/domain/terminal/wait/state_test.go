package wait_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/terminal/wait"

	"github.com/stretchr/testify/assert"
)

func TestState_Equal(t *testing.T) {
	trust := wait.State{Waiting: true, Kind: wait.Trust, Answers: []wait.Answer{{ID: "yes", Keys: "1"}}}
	tests := []struct {
		name  string
		left  wait.State
		right wait.State
		want  bool
	}{
		{name: "identical waits", left: trust, right: trust, want: true},
		{name: "waiting differs", left: trust, right: wait.State{Kind: wait.Trust, Answers: trust.Answers}},
		{name: "kind differs", left: trust, right: wait.State{Waiting: true, Kind: "other", Answers: trust.Answers}},
		{name: "answers differ", left: trust, right: wait.State{Waiting: true, Kind: wait.Trust}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.left.Equal(tt.right))
		})
	}
}
