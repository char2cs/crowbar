package agent_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type deadlineStdin struct {
	plainStdin
	deadline time.Time
	err      error
}

func (d *deadlineStdin) SetWriteDeadline(
	t time.Time,
) error {
	d.deadline = t
	return d.err
}

func TestDeadlineInput_ForwardsTheWriteDeadlineWhenTheInputHasOne(t *testing.T) {
	boom := errors.New("boom")
	deadline := time.Unix(100, 0)
	tests := []struct {
		name    string
		input   *deadlineStdin
		wantErr error
	}{
		{"forwards", &deadlineStdin{}, nil},
		{"reports the input's refusal", &deadlineStdin{err: boom}, boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdio := agent.JSONRPCStdio(fakeProcess{in: tt.input, out: io.NopCloser(strings.NewReader(""))})

			err := stdio.In.SetWriteDeadline(deadline)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, deadline, tt.input.deadline)
		})
	}
}

func TestDeadlineInput_ToleratesInputsWithoutDeadlines(t *testing.T) {
	stdio := agent.JSONRPCStdio(fakeProcess{in: &plainStdin{}, out: io.NopCloser(strings.NewReader(""))})

	require.NoError(t, stdio.In.SetWriteDeadline(time.Unix(100, 0)))
}
