package witresult_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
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
			result := witresult.FolderResult("ok", tt.writer)

			require.Equal(t, tt.failed, result.Failed)
		})
	}
}
