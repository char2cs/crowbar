package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
)

func TestStarted(t *testing.T) {
	tests := []struct {
		name  string
		state string
		want  bool
	}{
		{name: "ready", state: "ready", want: true},
		{name: "working", state: "running", want: true},
		{name: "pending", state: thread.PendingState},
		{name: "failed", state: thread.FailedState},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, thread.Started(tc.state))
		})
	}
}
