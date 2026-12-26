package ext_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestStatusFailuresMapToProblems(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "bad extension id", target: "/ext/Bad_Id/status", wantStatus: http.StatusBadRequest, wantBody: "extension id"},
		{name: "coded failure", target: "/ext/git/status", err: problem.New(problem.NotFound, "no such extension"), wantStatus: http.StatusNotFound, wantBody: "no such extension"},
		{name: "unexpected failure", target: "/ext/git/status", err: errors.New("cache"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			h.statuses.err = tt.err
			rec := h.send(t, http.MethodGet, tt.target, "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func TestStatusReportsLiveCounters(t *testing.T) {
	h := newHarness(t)
	h.statuses.status = ext.Status{
		Instances: 2, MemoryBytes: 4096, Calls: 10, Timeouts: 1, Crashes: 3,
		CacheEntries: 5, LastLimit: "memory", P50Millis: 12, P95Millis: 90,
	}
	rec := h.send(t, http.MethodGet, "/ext/git/status", "")
	require.Equal(t, http.StatusOK, rec.Code)
	for _, want := range []string{
		`"instances":2`, `"memoryBytes":4096`, `"calls":10`, `"timeouts":1`, `"crashes":3`,
		`"cacheEntries":5`, `"lastLimit":"memory"`, `"p50Ms":12`, `"p95Ms":90`,
	} {
		require.Contains(t, rec.Body.String(), want)
	}
	require.Equal(t, "git", h.statuses.id.String())
}
