package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

const newToken = "new-token"

func pairedAgain() *memoryClients {
	store := pairedStore()
	store.clients = append(store.clients, domainclient.Client{
		ID: "c2", Name: pairedName, TokenHash: domainclient.HashToken(newToken), Replaces: pairedID,
	})
	return store
}

func TestSuccession_TheFirstUseOfTheNewKeyEndsTheOldOne(t *testing.T) {
	t.Parallel()
	store := pairedAgain()
	engine := newRouter(store, auth.NewConns(), func(c *gin.Context) {
		if c.Query("hijack") == "" {
			c.Status(http.StatusNoContent)
			return
		}
		_, _, err := c.Writer.Hijack()
		assert.NoError(t, err)
	})
	stream := &hijackRecorder{ResponseRecorder: httptest.NewRecorder()}
	request := tlsRequest(t, "Bearer "+token)
	request.URL.RawQuery = "hijack=1"
	engine.ServeHTTP(stream, request)

	for _, step := range []struct {
		token string
		want  int
	}{
		{token: token, want: http.StatusNoContent},
		{token: newToken, want: http.StatusNoContent},
		{token: token, want: http.StatusUnauthorized},
	} {
		answer := httptest.NewRecorder()
		engine.ServeHTTP(answer, tlsRequest(t, "Bearer "+step.token))
		require.Equal(t, step.want, answer.Code, step.token)
	}
	_, err := stream.peer.Read(make([]byte, 1))
	assert.Error(t, err, "what the old key had opened is closed")
}

func TestSuccession_AFailureLeavesTheNewKeyWorking(t *testing.T) {
	t.Parallel()
	store := pairedAgain()
	store.revokeErr = http.ErrServerClosed
	engine := newRouter(store, auth.NewConns(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for _, held := range []string{newToken, token} {
		answer := httptest.NewRecorder()
		engine.ServeHTTP(answer, tlsRequest(t, "Bearer "+held))
		assert.Equal(t, http.StatusNoContent, answer.Code, held)
	}
	store.revokeErr = nil
	for _, step := range []struct {
		token string
		want  int
	}{
		{token: newToken, want: http.StatusNoContent},
		{token: token, want: http.StatusUnauthorized},
	} {
		answer := httptest.NewRecorder()
		engine.ServeHTTP(answer, tlsRequest(t, "Bearer "+step.token))
		assert.Equal(t, step.want, answer.Code, step.token)
	}
}
