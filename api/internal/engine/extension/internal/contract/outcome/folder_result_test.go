package outcome_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestFoldersResultSeparatesGuestErrorsFromHostErrors(t *testing.T) {
	tests := []struct {
		name   string
		writer error
		failed bool
	}{
		{name: "success", failed: false},
		{name: "a refusal is the guest's result, never a trap", writer: fault.Invalid{Reason: "no"}, failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld()
			w.RemoveErr = tt.writer

			result, err := w.Api().Remove(w.UserCtx(t), foldertest.SpaceID, foldertest.RepoKey)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
		})
	}
}
