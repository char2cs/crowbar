package row_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/row"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type rows map[string]string

func (r rows) RowSpace(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	if folderID == "broken" {
		return "", errors.New("store down")
	}
	space, found := r[folderID]
	if !found {
		return "", problem.New(problem.NotFound, "no such folder")
	}
	return space, nil
}

func TestAddress_NamesTheRowToWhatIsMountedUnderIt(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		status int
		body   string
	}{
		{"a row of the space is addressed by its own id", "/v1/spaces/s1/folders/r1/probe", http.StatusOK, "r1"},
		{"a row of another space is not there", "/v1/spaces/s2/folders/r1/probe", http.StatusNotFound, ""},
		{"an unknown row is not there", "/v1/spaces/s1/folders/ghost/probe", http.StatusNotFound, ""},
		{"a failing lookup is told as such", "/v1/spaces/s1/folders/broken/probe", http.StatusInternalServerError, ""},
	}
	engine := gin.New()
	group := engine.Group("/v1/spaces/:id/folders/:fid", row.Address(rows{"r1": "s1"}))
	group.GET("/probe", func(c *gin.Context) { c.String(http.StatusOK, c.Param("id")) })
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			engine.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, http.NoBody))

			assert.Equal(t, tc.status, rec.Code)
			if tc.body != "" {
				assert.Equal(t, tc.body, rec.Body.String())
			}
		})
	}
}
