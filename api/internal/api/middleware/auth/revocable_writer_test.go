package auth_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
)

type hijackCase struct {
	name      string
	revoke    bool
	wantError error
}

func (tt hijackCase) run(
	t *testing.T,
) {
	t.Parallel()
	store := pairedStore()
	var hijackErr error
	r := newRouter(store, auth.NewConns(), func(c *gin.Context) {
		if tt.revoke {
			store.revoke(pairedID)
		}
		_, _, hijackErr = c.Writer.Hijack()
	})
	rec := &hijackRecorder{ResponseRecorder: httptest.NewRecorder()}

	r.ServeHTTP(rec, tlsRequest(t, "Bearer "+token))

	if tt.wantError == nil {
		require.NoError(t, hijackErr)
		return
	}
	assert.ErrorIs(t, hijackErr, tt.wantError)
}

func TestRevocableWriter_HijackRechecksTheClient(t *testing.T) {
	t.Parallel()
	tests := []hijackCase{
		{name: "still paired"},
		{name: "revoked during the upgrade", revoke: true, wantError: auth.ErrClientRevoked},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
