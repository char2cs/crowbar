package record_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDelete(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"deletes the thread and reports the taken ones", nil, http.StatusOK, `"takenChatIds":["t-9"]`},
		{"working subtree is refused with its problem code", problem.New(problem.TreeSubtreeWorking, "busy"), http.StatusConflict, "tree_subtree_working"},
		{"failure is reported", errEngine, http.StatusInternalServerError, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.mutateErr = tt.err
			fake.taken = []string{"t-9"}

			rec := serve(t, newEngine(t, fake), http.MethodDelete, "/"+threadID, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantCode)
			require.Equal(t, structure.DeleteRequest{Space: spaceID, ID: threadID, Operation: operationID}, fake.deleted)
		})
	}
}
