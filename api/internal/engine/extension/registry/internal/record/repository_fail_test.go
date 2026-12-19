package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type failCase struct {
	name      string
	installed bool
	want      record.State
	reason    string
}

func TestRepository_FailRecordsAQueueFailureOnlyWhereNothingIsInstalled(t *testing.T) {
	tests := []failCase{
		{name: "an id never installed", want: record.StateQueueFailed, reason: "bad digest"},
		{name: "an id already installed", installed: true, want: record.StateOff},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c failCase) check(t *testing.T) {
	repo := repositoryOn(newBackend())
	if c.installed {
		require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))
	}

	require.NoError(t, repo.Fail(t.Context(), "quill", "bad digest"))

	found, err := repo.Find(t.Context(), extension.ID("quill"))
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, c.want, found.State)
	assert.Equal(t, c.reason, found.Reason)
}

func TestRepository_FailReportsAWriteFailure(t *testing.T) {
	backend := newBackend()
	backend.crashAt = 1

	err := repositoryOn(backend).Fail(t.Context(), "quill", "boom")

	require.ErrorIs(t, err, errCrash)
}
