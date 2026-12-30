package command_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"
)

func TestRecordSetTimeLimit(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)

	got, err := h.Records.Apply(t.Context(), command.SetTimeLimit{ThreadID: threadID, Limit: time.Hour, Worked: time.Minute})

	require.NoError(t, err)
	assert.Equal(t, time.Hour, got.TimeLimit)
	assert.Equal(t, time.Minute, got.Worked)
}

func TestRecordSetTimeLimit_NeedsAThread(t *testing.T) {
	_, err := open(t).Records.Apply(t.Context(), command.SetTimeLimit{ThreadID: "missing", Limit: time.Hour})

	require.Error(t, err)
}
