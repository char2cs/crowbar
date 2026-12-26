package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
)

func TestList(t *testing.T) {
	tests := []struct {
		name       string
		records    map[string]threadview.View
		err        error
		wantStatus int
		wantBody   string
	}{
		{"serves the threads of the space", map[string]threadview.View{threadID: {ID: threadID, Space: spaceID, Title: "Fix"}}, nil, http.StatusOK, `"title":"Fix"`},
		{"serves an empty array when there are none", nil, nil, http.StatusOK, `"data":[]`},
		{"failure is reported", nil, errEngine, http.StatusInternalServerError, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.err = tt.err
			fake.records = tt.records

			rec := serve(t, newEngine(t, fake), http.MethodGet, "", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
