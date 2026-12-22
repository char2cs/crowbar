package crowbar_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
)

func TestDaemonRoutes(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	tests := []struct {
		name    string
		method  string
		path    string
		body    any
		wantErr bool
	}{
		{name: "health", method: http.MethodGet, path: "/v1/health"},
		{name: "power", method: http.MethodPost, path: "/v1/extensions/sample/enable"},
		{name: "action", method: http.MethodPost, path: "/v1/ext/sample/action", body: map[string]string{"id": "ping"}},
		{name: "refused action", method: http.MethodPost, path: "/v1/ext/sample/action", body: map[string]string{"id": "refused"}, wantErr: true},
		{name: "arming without a fact", method: http.MethodPost, path: "/testhooks/exit", body: map[string]string{}, wantErr: true},
		{name: "disarm", method: http.MethodDelete, path: "/testhooks/exit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sess.Client().Call(ctx, tt.method, tt.path, tt.body, nil)
			require.Equal(t, tt.wantErr, err != nil, err)
		})
	}
}
