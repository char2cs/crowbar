package route_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
)

type mutatingRoutesCase struct {
	name    string
	files   fstest.MapFS
	want    []route.Route
	wantErr bool
}

func TestMutatingRoutes(t *testing.T) {
	tests := []mutatingRoutesCase{
		{
			name: "keeps the methods the idempotency guard keys and sorts by action",
			files: fstest.MapFS{
				"v1/a.yaml": {Data: []byte("b.delete: {method: DELETE, path: /v1/b}\na.get: {method: GET, path: /v1/a}\nz.put: {method: PUT, path: /v1/z}\n")},
				"v1/b.yaml": {Data: []byte("a.post: {method: POST, path: /v1/a}\nc.patch: {method: PATCH, path: \"/v1/c/{id}\"}\n")},
				"v0/c.yaml": {Data: []byte("old.post: {method: POST, path: /old}\n")},
			},
			want: []route.Route{
				{Action: "a.post", Method: "POST", Path: "/v1/a"},
				{Action: "b.delete", Method: "DELETE", Path: "/v1/b"},
				{Action: "c.patch", Method: "PATCH", Path: "/v1/c/{id}"},
			},
		},
		{
			name:  "test hooks are not shipped routes",
			files: fstest.MapFS{"v1/a.yaml": {Data: []byte("a.crash: {method: POST, path: \"/testhooks/a/crash\"}\n")}},
		},
		{name: "a table without a path is refused", files: fstest.MapFS{"v1/a.yaml": {Data: []byte("a.post: {method: POST}\n")}}, wantErr: true},
		{name: "no tables give no routes", files: fstest.MapFS{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (tc mutatingRoutesCase) check(t *testing.T) {
	got, err := route.MutatingRoutes(tc.files)
	if tc.wantErr {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Equal(t, tc.want, got)
}

func TestTheShippedBindingTablesHaveMutatingRoutes(t *testing.T) {
	routes, err := route.MutatingRoutes(double.Tables())
	require.NoError(t, err)
	require.NotEmpty(t, routes)
}

func TestReplacingRoutes(t *testing.T) {
	files := fstest.MapFS{
		"v1/a.yaml": {Data: []byte("b.put: {method: PUT, path: /v1/b}\na.post: {method: POST, path: /v1/a}\na.put: {method: PUT, path: /v1/a}\n")},
		"v0/c.yaml": {Data: []byte("old.put: {method: PUT, path: /old}\n")},
	}

	got, err := route.ReplacingRoutes(files)

	require.NoError(t, err)
	require.Equal(t, []route.Route{{Action: "a.put", Method: "PUT", Path: "/v1/a"}, {Action: "b.put", Method: "PUT", Path: "/v1/b"}}, got)
}

func TestTheShippedBindingTablesHaveReplacingRoutes(t *testing.T) {
	routes, err := route.ReplacingRoutes(double.Tables())
	require.NoError(t, err)
	require.NotEmpty(t, routes)
}
