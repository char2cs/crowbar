package lookup_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

func storedThread(
	found error,
) func(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return func(
		context.Context,
		string,
	) (
		record.Record,
		error,
	) {
		return record.Record{Cwd: "/work"}, found
	}
}

func TestThreadLookup_PresenceAndCwdFollowTheStoredRecord(t *testing.T) {
	broken := errors.New("broken store")
	tests := []struct {
		name    string
		found   error
		present bool
		failed  bool
		cwd     string
	}{
		{name: "a stored thread", present: true, cwd: "/work"},
		{name: "a missing thread", found: problem.ErrNotFound},
		{name: "a failing store", found: broken, failed: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			present, err := lookup.NewPresence(storedThread(tc.found)).Present(t.Context(), "t1")
			cwd, cwdErr := lookup.NewDirs(storedThread(tc.found)).Cwd(t.Context(), "t1")

			assert.Equal(t, tc.present, present)
			assert.Equal(t, tc.failed, err != nil)
			assert.Equal(t, tc.cwd, cwd)
			require.Equal(t, tc.found != nil, cwdErr != nil)
		})
	}
}
