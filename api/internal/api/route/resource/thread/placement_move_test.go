package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

func TestPlace(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		want       structure.MoveThreadRequest
	}{
		{
			"moves the thread within the space",
			`{"parentId":"f2","index":3,"requestId":"r1"}`, nil, http.StatusOK,
			structure.MoveThreadRequest{Space: spaceID, ID: threadID, Parent: "f2", Index: 3, RequestID: "r1"},
		},
		{"malformed body is refused", `{`, nil, http.StatusBadRequest, structure.MoveThreadRequest{}},
		{
			"failure is reported", `{"parentId":"f2"}`, errEngine, http.StatusInternalServerError,
			structure.MoveThreadRequest{Space: spaceID, ID: threadID, Parent: "f2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.mutateErr = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodPatch, "/"+threadID+"/placement", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.want, fake.moved)
		})
	}
}
