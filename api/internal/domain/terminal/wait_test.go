package terminal_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"
)

func TestAgentTerminalWait_Equal(t *testing.T) {
	trust := terminal.Wait{Waiting: true, Kind: terminal.WaitTrust, Answers: []terminal.Answer{{ID: "yes", Keys: "1"}}}
	tests := []struct {
		name  string
		left  terminal.Wait
		right terminal.Wait
		want  bool
	}{
		{name: "identical waits", left: trust, right: trust, want: true},
		{name: "waiting differs", left: trust, right: terminal.Wait{Kind: terminal.WaitTrust, Answers: trust.Answers}},
		{name: "kind differs", left: trust, right: terminal.Wait{Waiting: true, Kind: "other", Answers: trust.Answers}},
		{name: "answers differ", left: trust, right: terminal.Wait{Waiting: true, Kind: terminal.WaitTrust}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.left.Equal(tt.right))
		})
	}
}
