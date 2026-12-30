package terminal_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScopeRoutes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{name: "thread list", method: http.MethodGet, path: "/v1/threads/t1/terminals", status: http.StatusOK},
		{name: "thread create", method: http.MethodPost, path: "/v1/threads/t1/terminals", body: `{"profileId":"p1"}`, status: http.StatusCreated},
		{name: "thread kill", method: http.MethodDelete, path: "/v1/threads/t1/terminals/s1", status: http.StatusOK},
		{name: "space list", method: http.MethodGet, path: "/v1/spaces/sp1/terminals", status: http.StatusOK},
		{name: "space create", method: http.MethodPost, path: "/v1/spaces/sp1/terminals", status: http.StatusCreated},
		{name: "row list", method: http.MethodGet, path: "/v1/rows/r1/terminals", status: http.StatusOK},
		{name: "row create", method: http.MethodPost, path: "/v1/rows/r1/terminals", status: http.StatusCreated},
		{name: "row kill", method: http.MethodDelete, path: "/v1/rows/r1/terminals/s1", status: http.StatusOK},
		{name: "space kill", method: http.MethodDelete, path: "/v1/spaces/sp1/terminals/s1", status: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			router := newRouter(&fakeAccess{created: "s1"})
			rec := do(router, tc.method, tc.path, tc.body)
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
		})
	}
}
