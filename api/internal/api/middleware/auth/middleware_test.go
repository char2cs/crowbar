package auth_test

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

const (
	token       = "secret-token"
	pairedID    = "c1"
	pairedName  = "phone"
	route       = "/v1/x"
	notPaired   = "client is not paired"
	lookupError = "client lookup failed"
)

type memoryClients struct {
	mu      sync.Mutex
	clients []domainclient.Client
	err     error

	revokeErr error
}

func (m *memoryClients) List(
	_ context.Context,
) (
	[]domainclient.Client,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]domainclient.Client(nil), m.clients...), m.err
}

func epoch() time.Time {
	return time.Unix(0, 0)
}

func (m *memoryClients) Revoke(
	_ context.Context,
	id string,
	_ time.Time,
) error {
	if m.revokeErr != nil {
		return m.revokeErr
	}
	m.revoke(id)
	return nil
}

func (m *memoryClients) revoke(
	id string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.clients {
		if m.clients[i].ID == id {
			at := m.clients[i].PairedAt
			m.clients[i].RevokedAt = &at
		}
	}
}

func pairedStore() *memoryClients {
	return &memoryClients{clients: []domainclient.Client{{
		ID:        pairedID,
		Name:      pairedName,
		TokenHash: domainclient.HashToken(token),
	}}}
}

type hijackRecorder struct {
	*httptest.ResponseRecorder
	peer net.Conn
}

func (h *hijackRecorder) Hijack() (
	net.Conn,
	*bufio.ReadWriter,
	error,
) {
	server, peer := net.Pipe()
	h.peer = peer
	return server, bufio.NewReadWriter(bufio.NewReader(server), bufio.NewWriter(server)), nil
}

func newRouter(
	clients auth.ClientRoster,
	conns *auth.Conns,
	handler gin.HandlerFunc,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(auth.Middleware(clients, conns, epoch))
	r.GET(route, handler)
	return r
}

func plainRequest(
	t *testing.T,
) *http.Request {
	t.Helper()
	return httptest.NewRequestWithContext(t.Context(), http.MethodGet, route, http.NoBody)
}

func tlsRequest(
	t *testing.T,
	authorization string,
) *http.Request {
	t.Helper()
	req := plainRequest(t)
	req.TLS = &tls.ConnectionState{}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	return req
}

type authCase struct {
	name          string
	overTLS       bool
	authorization string
	store         *memoryClients
	wantStatus    int
	wantMessage   string
	wantPaired    bool
}

func (tt authCase) run(
	t *testing.T,
) {
	t.Parallel()
	var gotClient paired.Client
	var gotPaired bool
	r := newRouter(tt.store, auth.NewConns(), func(c *gin.Context) {
		gotClient, gotPaired = paired.From(c.Request.Context())
		c.Status(http.StatusNoContent)
	})
	req := plainRequest(t)
	if tt.overTLS {
		req = tlsRequest(t, tt.authorization)
	}

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, tt.wantStatus, rec.Code)
	assert.Equal(t, tt.wantPaired, gotPaired)
	assert.Contains(t, rec.Body.String(), tt.wantMessage)
	if tt.wantPaired {
		assert.Equal(t, paired.Client{ID: pairedID, Name: pairedName}, gotClient)
	}
}

func TestMiddleware_Authenticates(t *testing.T) {
	t.Parallel()
	tests := []authCase{
		{name: "plaintext passes without a token", store: pairedStore(), wantStatus: http.StatusNoContent},
		{name: "tls without header", overTLS: true, store: pairedStore(), wantStatus: http.StatusUnauthorized, wantMessage: notPaired},
		{name: "tls with a non bearer scheme", overTLS: true, authorization: "Basic abc", store: pairedStore(), wantStatus: http.StatusUnauthorized, wantMessage: notPaired},
		{name: "tls with an empty bearer", overTLS: true, authorization: "Bearer   ", store: pairedStore(), wantStatus: http.StatusUnauthorized, wantMessage: notPaired},
		{name: "tls with an unknown token", overTLS: true, authorization: "Bearer other", store: pairedStore(), wantStatus: http.StatusUnauthorized, wantMessage: notPaired},
		{name: "tls with a lookup failure", overTLS: true, authorization: "Bearer " + token, store: &memoryClients{err: errors.New("store down")}, wantStatus: http.StatusInternalServerError, wantMessage: lookupError},
		{name: "tls with a paired token", overTLS: true, authorization: "Bearer " + token, store: pairedStore(), wantStatus: http.StatusNoContent, wantPaired: true},
		{name: "tls with surrounding space", overTLS: true, authorization: "Bearer  " + token + " ", store: pairedStore(), wantStatus: http.StatusNoContent, wantPaired: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
