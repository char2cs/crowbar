package placement_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
)

func TestPlace(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		want       structure.MoveRequest
	}{
		{
			"moves the thread within the space",
			`{"parentId":"f2","index":3,"requestId":"r1","following":["t4","f5"]}`, nil, http.StatusOK,
			structure.MoveRequest{Space: spaceID, ID: threadID, Parent: "f2", Index: 3, RequestID: "r1", Following: []string{"t4", "f5"}},
		},
		{"malformed body is refused", `{`, nil, http.StatusBadRequest, structure.MoveRequest{}},
		{
			"failure is reported", `{"parentId":"f2"}`, errEngine, http.StatusInternalServerError,
			structure.MoveRequest{Space: spaceID, ID: threadID, Parent: "f2"},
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
