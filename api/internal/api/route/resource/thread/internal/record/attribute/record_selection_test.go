package attribute_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSelection(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   [3]string
	}{
		{"stores the selection", `{"model":"m","effort":"high"}`, nil, http.StatusNoContent, [3]string{threadID, "m", "high"}},
		{"malformed body is refused", `{`, nil, http.StatusBadRequest, [3]string{}},
		{"failure is reported", `{"model":"m"}`, errEngine, http.StatusInternalServerError, [3]string{threadID, "m", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.mutateErr = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodPatch, "/"+threadID+"/selection", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantCall, fake.selected)
		})
	}
}
