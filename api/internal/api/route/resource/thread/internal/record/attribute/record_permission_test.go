package attribute_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPermissionLevel(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   [2]string
		wantBody   string
	}{
		{"stores the level and answers the id", `{"level":"auto"}`, nil, http.StatusOK, [2]string{threadID, "auto"}, `"id":"` + threadID + `"`},
		{"malformed body is refused", `{`, nil, http.StatusBadRequest, [2]string{}, ""},
		{"failure is reported", `{"level":"auto"}`, errEngine, http.StatusInternalServerError, [2]string{threadID, "auto"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.mutateErr = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodPut, "/"+threadID+"/permission-level", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantCall, fake.level)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
