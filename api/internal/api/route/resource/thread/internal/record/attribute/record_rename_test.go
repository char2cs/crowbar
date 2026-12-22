package attribute_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRename(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		body       string
		err        error
		wantStatus int
		wantCall   [3]string
	}{
		{"renames with the source", "?source=agent", `{"title":"New"}`, nil, http.StatusNoContent, [3]string{threadID, "New", "agent"}},
		{"renames without a source", "", `{"title":"New"}`, nil, http.StatusNoContent, [3]string{threadID, "New", ""}},
		{"malformed body is refused", "", `{`, nil, http.StatusBadRequest, [3]string{}},
		{"failure is reported", "", `{"title":"New"}`, errEngine, http.StatusInternalServerError, [3]string{threadID, "New", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.mutateErr = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodPost, "/"+threadID+"/rename"+tt.query, tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantCall, fake.renamed)
		})
	}
}
